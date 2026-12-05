package com.samec.app.data

import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpMethod
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertNull

class ApiClientTest {
    private val jsonHeaders = headersOf(HttpHeaders.ContentType, "application/json")

    private val userJson = """{"id":"u1","email":"a@b.c","name":"Alice","role":"user","emailVerifiedAt":null,"extra":"ignored"}"""

    @Test
    fun loginParsesResponseAndHitsTheRightUrl() = runTest {
        val engine = MockEngine { req ->
            assertEquals("https://api.test/api/v1/auth/login", req.url.toString())
            assertEquals(HttpMethod.Post, req.method)
            assertNull(req.headers[HttpHeaders.Authorization])
            respond("""{"token":"t1","expiresAt":"2030-01-01T00:00:00Z","user":$userJson}""", HttpStatusCode.OK, jsonHeaders)
        }
        val api = ApiClient("https://api.test/", tokenProvider = { null }, engine = engine)

        val r = api.login("a@b.c", "password1")

        assertEquals("t1", r.token)
        assertEquals("Alice", r.user.name)
    }

    @Test
    fun authorizedCallsSendBearerToken() = runTest {
        val engine = MockEngine { req ->
            assertEquals("Bearer secret", req.headers[HttpHeaders.Authorization])
            respond("""[{"id":"n1","title":"Hello","body":"","createdAt":"2026-01-01T00:00:00Z"}]""", HttpStatusCode.OK, jsonHeaders)
        }
        val api = ApiClient("https://api.test", tokenProvider = { "secret" }, engine = engine)

        val notes = api.notes()

        assertEquals(listOf("Hello"), notes.map { it.title })
    }

    @Test
    fun errorsAreMappedToApiException() = runTest {
        val engine = MockEngine {
            respond("""{"error":"invalid email or password"}""", HttpStatusCode.Unauthorized, jsonHeaders)
        }
        val api = ApiClient("https://api.test", tokenProvider = { null }, engine = engine)

        val e = assertFailsWith<ApiException> { api.login("a@b.c", "wrong") }

        assertEquals(401, e.status)
        assertEquals("invalid email or password", e.message)
    }
}
