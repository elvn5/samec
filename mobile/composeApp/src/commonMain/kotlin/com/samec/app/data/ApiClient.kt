package com.samec.app.data

import io.ktor.client.HttpClient
import io.ktor.client.HttpClientConfig
import io.ktor.client.call.body
import io.ktor.client.engine.HttpClientEngine
import io.ktor.client.plugins.HttpTimeout
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.client.plugins.defaultRequest
import io.ktor.client.request.bearerAuth
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.request.patch
import io.ktor.client.request.post
import io.ktor.client.request.put
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.http.ContentType
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.contentType
import io.ktor.http.encodeURLPathPart
import io.ktor.http.isSuccess
import io.ktor.serialization.kotlinx.json.json
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.json.Json

/**
 * Typed client for the Samec REST API (`/api/v1`).
 *
 * Keeps the access/refresh token pair in [store]. An authorized call that gets 401 refreshes the
 * pair once (serialised by a mutex, so parallel calls never replay a rotated refresh token) and
 * retries; if the refresh is rejected the tokens are cleared, [signedIn] turns false and the 401
 * is rethrown. [engine] is injectable for tests; by default Ktor picks the platform engine.
 */
class ApiClient(
    baseUrl: String,
    private val store: TokenStore,
    engine: HttpClientEngine? = null,
    userAgent: String = "samec-mobile/1.0",
) {
    private val json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
    }

    private val apiRoot = baseUrl.trimEnd('/') + "/api/v1/"
    private val refreshMutex = Mutex()

    private val configure: HttpClientConfig<*>.() -> Unit = {
        expectSuccess = false
        install(ContentNegotiation) { json(json) }
        install(HttpTimeout) {
            connectTimeoutMillis = 15_000
            requestTimeoutMillis = 30_000
        }
        defaultRequest {
            url(apiRoot)
            contentType(ContentType.Application.Json)
            header(HttpHeaders.UserAgent, userAgent)
        }
    }

    private val http: HttpClient = if (engine != null) HttpClient(engine, configure) else HttpClient(configure)

    private val _signedIn = MutableStateFlow(store.tokens != null)

    /** False once the user signs out or the server rejects the refresh token. */
    val signedIn: StateFlow<Boolean> = _signedIn.asStateFlow()

    private fun setTokens(tokens: Tokens?) {
        store.tokens = tokens
        _signedIn.value = tokens != null
    }

    private suspend inline fun <reified T> HttpResponse.bodyOrThrow(): T {
        ensureSuccess()
        return body()
    }

    private suspend fun HttpResponse.ensureSuccess() {
        if (!status.isSuccess()) {
            val message = runCatching { body<ErrorBody>().error }.getOrNull() ?: status.description
            throw ApiException(status.value, message)
        }
    }

    /** Sends [request] with the access token; on 401 refreshes once and retries. */
    private suspend fun authorized(request: suspend (accessToken: String) -> HttpResponse): HttpResponse {
        val tokens = store.tokens ?: run {
            setTokens(null)
            throw ApiException(401, "Not signed in")
        }
        val first = request(tokens.accessToken)
        if (first.status != HttpStatusCode.Unauthorized) return first
        val fresh = refresh(usedAccessToken = tokens.accessToken) ?: return first
        return request(fresh)
    }

    /** Returns a new access token, or null (and signs out) when the refresh token is rejected. */
    private suspend fun refresh(usedAccessToken: String): String? = refreshMutex.withLock {
        val current = store.tokens ?: return null
        // Another coroutine already refreshed while we waited for the lock.
        if (current.accessToken != usedAccessToken) return current.accessToken
        val response = http.post("auth/refresh") { setBody(RefreshRequest(current.refreshToken)) }
        if (response.status == HttpStatusCode.Unauthorized || response.status == HttpStatusCode.BadRequest) {
            setTokens(null)
            return null
        }
        save(response.bodyOrThrow())
    }

    private fun save(r: AuthResponse): String {
        setTokens(Tokens(r.accessToken, r.refreshToken))
        return r.accessToken
    }

    // ---- auth ----

    suspend fun login(email: String, password: String): AuthResponse =
        http.post("auth/login") { setBody(LoginRequest(email.trim(), password)) }
            .bodyOrThrow<AuthResponse>()
            .also { save(it) }

    suspend fun register(email: String, password: String, name: String): AuthResponse =
        http.post("auth/register") { setBody(RegisterRequest(email.trim(), password, name.trim())) }
            .bodyOrThrow<AuthResponse>()
            .also { save(it) }

    suspend fun forgotPassword(email: String) {
        http.post("auth/forgot-password") { setBody(EmailRequest(email.trim())) }.ensureSuccess()
    }

    suspend fun resendVerification() {
        authorized { http.post("auth/resend-verification") { bearerAuth(it) } }.ensureSuccess()
    }

    /**
     * Signs out locally at once (signedIn turns false before the first suspension), then revokes
     * the session on the server, refreshing first if the access token has expired. Best effort.
     */
    suspend fun logout() {
        val tokens = store.tokens ?: return
        setTokens(null)
        runCatching {
            var response = http.post("auth/logout") { bearerAuth(tokens.accessToken) }
            if (response.status == HttpStatusCode.Unauthorized) {
                response = http.post("auth/refresh") { setBody(RefreshRequest(tokens.refreshToken)) }
                if (response.status.isSuccess()) {
                    val fresh = response.body<AuthResponse>().accessToken
                    http.post("auth/logout") { bearerAuth(fresh) }
                }
            }
        }
    }

    // ---- account ----

    suspend fun me(): User = authorized { http.get("me") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun updateName(name: String): User =
        authorized {
            http.patch("me") {
                bearerAuth(it)
                setBody(UpdateMeRequest(name.trim()))
            }
        }.bodyOrThrow()

    suspend fun changePassword(currentPassword: String, newPassword: String) {
        authorized {
            http.post("me/password") {
                bearerAuth(it)
                setBody(ChangePasswordRequest(currentPassword, newPassword))
            }
        }.ensureSuccess()
    }

    suspend fun sessions(): List<Session> = authorized { http.get("me/sessions") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun revokeSession(id: String) {
        authorized { http.delete("me/sessions/${id.encodeURLPathPart()}") { bearerAuth(it) } }.ensureSuccess()
    }

    suspend fun revokeOtherSessions() {
        authorized { http.delete("me/sessions") { bearerAuth(it) } }.ensureSuccess()
    }

    suspend fun createTelegramLink(): TelegramLink =
        authorized { http.post("me/telegram") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun unlinkTelegram() {
        authorized { http.delete("me/telegram") { bearerAuth(it) } }.ensureSuccess()
    }

    // ---- notes ----

    suspend fun notes(): List<Note> = authorized { http.get("notes") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun createNote(title: String, body: String): Note =
        authorized {
            http.post("notes") {
                bearerAuth(it)
                setBody(NoteRequest(title.trim(), body))
            }
        }.bodyOrThrow()

    suspend fun updateNote(id: String, title: String, body: String): Note =
        authorized {
            http.put("notes/${id.encodeURLPathPart()}") {
                bearerAuth(it)
                setBody(NoteRequest(title.trim(), body))
            }
        }.bodyOrThrow()

    suspend fun deleteNote(id: String) {
        authorized { http.delete("notes/${id.encodeURLPathPart()}") { bearerAuth(it) } }.ensureSuccess()
    }
}
