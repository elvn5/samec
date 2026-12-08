package com.erkek.app.data

import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpMethod
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class NotesRepositoryTest {
    private val json = headersOf(HttpHeaders.ContentType, "application/json")

    private fun note(id: String, title: String) =
        """{"id":"$id","title":"$title","body":"","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}"""

    @Test
    fun keepsTheListInSyncWithCreateUpdateDelete() = runTest {
        val engine = MockEngine { req ->
            when (req.method to req.url.encodedPath) {
                HttpMethod.Get to "/api/v1/notes" -> respond("[${note("n1", "one")}]", HttpStatusCode.OK, json)
                HttpMethod.Post to "/api/v1/notes" -> respond(note("n2", "two"), HttpStatusCode.Created, json)
                HttpMethod.Put to "/api/v1/notes/n1" -> respond(note("n1", "uno"), HttpStatusCode.OK, json)
                HttpMethod.Delete to "/api/v1/notes/n2" -> respond("", HttpStatusCode.NoContent)
                else -> error("unexpected ${req.method.value} ${req.url}")
            }
        }
        val repo = NotesRepository(ApiClient("https://api.test", MemoryTokenStore(Tokens("a", "r")), engine))

        assertNull(repo.notes.value)
        repo.refresh()
        repo.create("two", "")
        assertEquals(listOf("two", "one"), repo.notes.value?.map { it.title })
        repo.update("n1", "uno", "")
        assertEquals("uno", repo.find("n1")?.title)
        repo.delete("n2")
        assertEquals(listOf("n1"), repo.notes.value?.map { it.id })
        repo.clear()
        assertNull(repo.notes.value)
    }
}
