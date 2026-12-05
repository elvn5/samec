package com.samec.app.data

import io.ktor.client.HttpClient
import io.ktor.client.HttpClientConfig
import io.ktor.client.call.body
import io.ktor.client.engine.HttpClientEngine
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.client.plugins.defaultRequest
import io.ktor.client.request.HttpRequestBuilder
import io.ktor.client.request.bearerAuth
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.post
import io.ktor.client.request.setBody
import io.ktor.client.statement.HttpResponse
import io.ktor.http.ContentType
import io.ktor.http.contentType
import io.ktor.http.isSuccess
import io.ktor.serialization.kotlinx.json.json
import kotlinx.serialization.json.Json

/**
 * Typed client for the Samec REST API (`/api/v1`).
 * [engine] is injectable for tests; by default Ktor picks the platform engine (OkHttp / Darwin).
 */
class ApiClient(
    baseUrl: String,
    private val tokenProvider: () -> String?,
    engine: HttpClientEngine? = null,
) {
    private val json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
    }

    private val apiRoot = baseUrl.trimEnd('/') + "/api/v1/"

    private val configure: HttpClientConfig<*>.() -> Unit = {
        expectSuccess = false
        install(ContentNegotiation) { json(json) }
        defaultRequest {
            url(apiRoot)
            contentType(ContentType.Application.Json)
        }
    }

    private val http: HttpClient = if (engine != null) HttpClient(engine, configure) else HttpClient(configure)

    private fun HttpRequestBuilder.auth() {
        tokenProvider()?.let { bearerAuth(it) }
    }

    private suspend inline fun <reified T> HttpResponse.bodyOrThrow(): T {
        if (!status.isSuccess()) {
            val message = runCatching { body<ErrorBody>().error }.getOrNull() ?: status.description
            throw ApiException(status.value, message)
        }
        return body()
    }

    private suspend fun HttpResponse.ensureSuccess() {
        if (!status.isSuccess()) {
            val message = runCatching { body<ErrorBody>().error }.getOrNull() ?: status.description
            throw ApiException(status.value, message)
        }
    }

    suspend fun login(email: String, password: String): AuthResponse =
        http.post("auth/login") { setBody(LoginRequest(email.trim(), password)) }.bodyOrThrow()

    suspend fun register(email: String, password: String, name: String): AuthResponse =
        http.post("auth/register") { setBody(RegisterRequest(email.trim(), password, name.trim())) }.bodyOrThrow()

    suspend fun me(): User = http.get("me") { auth() }.bodyOrThrow()

    suspend fun notes(): List<Note> = http.get("notes") { auth() }.bodyOrThrow()

    suspend fun createNote(title: String, body: String): Note =
        http.post("notes") {
            auth()
            setBody(NoteRequest(title.trim(), body))
        }.bodyOrThrow()

    suspend fun deleteNote(id: String) {
        http.delete("notes/$id") { auth() }.ensureSuccess()
    }
}
