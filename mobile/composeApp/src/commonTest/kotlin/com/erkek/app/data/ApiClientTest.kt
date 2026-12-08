package com.erkek.app.data

import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.client.engine.mock.toByteArray
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpMethod
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith
import kotlin.test.assertFalse
import kotlin.test.assertNull
import kotlin.test.assertTrue

class ApiClientTest {
    private val jsonHeaders = headersOf(HttpHeaders.ContentType, "application/json")

    private val userJson = """{"id":"u1","email":"a@b.c","name":"Alice","role":"user","emailVerifiedAt":null,"extra":"ignored"}"""

    private fun authJson(access: String, refresh: String) =
        """{"accessToken":"$access","accessTokenExpiresAt":"2030-01-01T00:00:00Z",""" +
            """"refreshToken":"$refresh","refreshTokenExpiresAt":"2030-02-01T00:00:00Z","user":$userJson}"""

    private val notesJson = """[{"id":"n1","title":"Hello","body":"","createdAt":"2026-01-01T00:00:00Z"}]"""

    @Test
    fun loginStoresTheTokenPair() = runTest {
        val engine = MockEngine { req ->
            assertEquals("https://api.test/api/v1/auth/login", req.url.toString())
            assertEquals(HttpMethod.Post, req.method)
            assertNull(req.headers[HttpHeaders.Authorization])
            assertEquals("erkek-mobile/1.0", req.headers[HttpHeaders.UserAgent])
            respond(authJson("a1", "r1"), HttpStatusCode.OK, jsonHeaders)
        }
        val store = MemoryTokenStore()
        val api = ApiClient("https://api.test/", store, engine)

        val r = api.login("a@b.c", "password1")

        assertEquals("Alice", r.user.name)
        assertEquals(Tokens("a1", "r1"), store.tokens)
        assertTrue(api.signedIn.value)
    }

    @Test
    fun authorizedCallsSendBearerToken() = runTest {
        val engine = MockEngine { req ->
            assertEquals("Bearer a1", req.headers[HttpHeaders.Authorization])
            respond(notesJson, HttpStatusCode.OK, jsonHeaders)
        }
        val api = ApiClient("https://api.test", MemoryTokenStore(Tokens("a1", "r1")), engine)

        assertEquals(listOf("Hello"), api.notes().map { it.title })
    }

    @Test
    fun expiredAccessTokenIsRefreshedAndTheCallRetried() = runTest {
        val calls = mutableListOf<String>()
        val engine = MockEngine { req ->
            calls += "${req.url.encodedPath} ${req.headers[HttpHeaders.Authorization]}"
            when (req.url.encodedPath) {
                "/api/v1/auth/refresh" -> {
                    assertEquals("""{"refreshToken":"r1"}""", req.body.toByteArray().decodeToString())
                    respond(authJson("a2", "r2"), HttpStatusCode.OK, jsonHeaders)
                }
                else ->
                    if (req.headers[HttpHeaders.Authorization] == "Bearer a2") respond(notesJson, HttpStatusCode.OK, jsonHeaders)
                    else respond("""{"error":"invalid or expired token"}""", HttpStatusCode.Unauthorized, jsonHeaders)
            }
        }
        val store = MemoryTokenStore(Tokens("a1", "r1"))
        val api = ApiClient("https://api.test", store, engine)

        assertEquals(1, api.notes().size)
        assertEquals(listOf("/api/v1/notes Bearer a1", "/api/v1/auth/refresh null", "/api/v1/notes Bearer a2"), calls)
        assertEquals(Tokens("a2", "r2"), store.tokens)
    }

    @Test
    fun rejectedRefreshSignsOut() = runTest {
        val engine = MockEngine {
            respond("""{"error":"session revoked"}""", HttpStatusCode.Unauthorized, jsonHeaders)
        }
        val store = MemoryTokenStore(Tokens("a1", "r1"))
        val api = ApiClient("https://api.test", store, engine)

        val e = assertFailsWith<ApiException> { api.me() }

        assertEquals(401, e.status)
        assertNull(store.tokens)
    }

    @Test
    fun errorsAreMappedToApiException() = runTest {
        val engine = MockEngine {
            respond("""{"error":"invalid email or password"}""", HttpStatusCode.Unauthorized, jsonHeaders)
        }
        val api = ApiClient("https://api.test", MemoryTokenStore(), engine)

        val e = assertFailsWith<ApiException> { api.login("a@b.c", "wrong") }

        assertEquals(401, e.status)
        assertEquals("invalid email or password", e.message)
        assertFalse(api.signedIn.value)
    }

    @Test
    fun logoutSignsOutLocallyEvenWhenTheServerIsUnreachable() = runTest {
        val engine = MockEngine { throw IllegalStateException("offline") }
        val store = MemoryTokenStore(Tokens("a1", "r1"))
        val api = ApiClient("https://api.test", store, engine)

        api.logout()

        assertNull(store.tokens)
        assertFalse(api.signedIn.value)
    }

    @Test
    fun logoutWithAnExpiredAccessTokenRefreshesThenRevokes() = runTest {
        val calls = mutableListOf<String>()
        val engine = MockEngine { req ->
            calls += "${req.url.encodedPath} ${req.headers[HttpHeaders.Authorization]}"
            when {
                req.url.encodedPath.endsWith("refresh") -> respond(authJson("a2", "r2"), HttpStatusCode.OK, jsonHeaders)
                req.headers[HttpHeaders.Authorization] == "Bearer a2" -> respond("", HttpStatusCode.NoContent)
                else -> respond("""{"error":"expired"}""", HttpStatusCode.Unauthorized, jsonHeaders)
            }
        }
        val store = MemoryTokenStore(Tokens("a1", "r1"))
        ApiClient("https://api.test", store, engine).logout()

        assertEquals(
            listOf("/api/v1/auth/logout Bearer a1", "/api/v1/auth/refresh null", "/api/v1/auth/logout Bearer a2"),
            calls,
        )
        assertNull(store.tokens)
    }
}
