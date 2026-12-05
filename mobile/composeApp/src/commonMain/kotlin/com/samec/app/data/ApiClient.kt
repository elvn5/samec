package com.samec.app.data

import io.ktor.client.HttpClient
import io.ktor.client.HttpClientConfig
import io.ktor.client.call.body
import io.ktor.client.engine.HttpClientEngine
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.client.plugins.defaultRequest
import io.ktor.client.request.bearerAuth
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.header
import io.ktor.client.request.post
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.http.ContentType
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.contentType
import io.ktor.http.isSuccess
import io.ktor.serialization.kotlinx.json.json
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.json.Json

/**
 * Typed client for the Samec REST API (`/api/v1`).
 *
 * Keeps the access/refresh token pair in [store]. An authorized call that gets 401 refreshes the
 * pair once (serialised by a mutex, so parallel calls never replay a rotated refresh token) and
 * retries; if the refresh is rejected the tokens are cleared and the 401 is rethrown.
 * [engine] is injectable for tests; by default Ktor picks the platform engine (OkHttp / Darwin).
 */
class ApiClient(
    baseUrl: String,
    private val store: TokenStore,
    engine: HttpClientEngine? = null,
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
        defaultRequest {
            url(apiRoot)
            contentType(ContentType.Application.Json)
            header(HttpHeaders.UserAgent, USER_AGENT)
        }
    }

    private val http: HttpClient = if (engine != null) HttpClient(engine, configure) else HttpClient(configure)

    val isSignedIn: Boolean get() = store.tokens != null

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
        val tokens = store.tokens ?: throw ApiException(401, "Not signed in")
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
            store.tokens = null
            return null
        }
        save(response.bodyOrThrow())
    }

    private fun save(r: AuthResponse): String {
        store.tokens = Tokens(r.accessToken, r.refreshToken)
        return r.accessToken
    }

    suspend fun login(email: String, password: String): AuthResponse =
        http.post("auth/login") { setBody(LoginRequest(email.trim(), password)) }
            .bodyOrThrow<AuthResponse>()
            .also { save(it) }

    suspend fun register(email: String, password: String, name: String): AuthResponse =
        http.post("auth/register") { setBody(RegisterRequest(email.trim(), password, name.trim())) }
            .bodyOrThrow<AuthResponse>()
            .also { save(it) }

    /** Revokes this device's session on the server (best effort) and forgets the tokens. */
    suspend fun logout() {
        if (store.tokens == null) return
        runCatching { authorized { token -> http.post("auth/logout") { bearerAuth(token) } } }
        store.tokens = null
    }

    suspend fun me(): User = authorized { http.get("me") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun notes(): List<Note> = authorized { http.get("notes") { bearerAuth(it) } }.bodyOrThrow()

    suspend fun createNote(title: String, body: String): Note =
        authorized {
            http.post("notes") {
                bearerAuth(it)
                setBody(NoteRequest(title.trim(), body))
            }
        }.bodyOrThrow()

    suspend fun deleteNote(id: String) {
        authorized { http.delete("notes/$id") { bearerAuth(it) } }.ensureSuccess()
    }

    private companion object {
        const val USER_AGENT = "samec-mobile/1.0"
    }
}
