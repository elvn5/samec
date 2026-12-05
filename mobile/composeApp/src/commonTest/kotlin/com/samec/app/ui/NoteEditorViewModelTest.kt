package com.samec.app.ui

import com.samec.app.data.ApiClient
import com.samec.app.data.MemoryTokenStore
import com.samec.app.data.NotesRepository
import com.samec.app.data.Tokens
import com.samec.app.ui.notes.NoteEditorViewModel
import io.ktor.client.engine.mock.MockEngine
import io.ktor.client.engine.mock.respond
import io.ktor.http.HttpHeaders
import io.ktor.http.HttpStatusCode
import io.ktor.http.headersOf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import kotlin.test.AfterTest
import kotlin.test.BeforeTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertIs
import kotlin.test.assertTrue

@OptIn(ExperimentalCoroutinesApi::class)
class NoteEditorViewModelTest {
    private val json = headersOf(HttpHeaders.ContentType, "application/json")

    @BeforeTest
    fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())

    @AfterTest
    fun tearDown() = Dispatchers.resetMain()

    private fun repo(status: HttpStatusCode, body: String) =
        NotesRepository(ApiClient("https://api.test", MemoryTokenStore(Tokens("a", "r")), MockEngine { respond(body, status, json) }))

    /** Requests run on Ktor's own threads, so wait in real time until the ViewModel settles. */
    private suspend fun awaitIdle(vm: NoteEditorViewModel) = withContext(Dispatchers.Default) {
        withTimeout(5_000) { while (vm.busy) delay(10) }
    }

    @Test
    fun createsANoteAndFinishes() = runTest {
        val repo = repo(HttpStatusCode.Created, """{"id":"n1","title":"Hi","body":"","createdAt":"2026-01-01T00:00:00Z"}""")
        val vm = NoteEditorViewModel(id = null, notes = repo)
        assertFalse(vm.canSave)

        vm.title = "Hi"
        vm.save()
        awaitIdle(vm)

        assertTrue(vm.finished)
        assertEquals(listOf("Hi"), repo.notes.value?.map { it.title })
    }

    @Test
    fun showsServerErrorsAndStaysOpen() = runTest {
        val vm = NoteEditorViewModel(id = null, notes = repo(HttpStatusCode.BadRequest, """{"error":"title is too long"}"""))
        vm.title = "Hi"
        vm.save()
        awaitIdle(vm)

        assertFalse(vm.finished)
        assertEquals(UiError.Server("title is too long"), vm.error)
    }

    @Test
    fun editingAMissingNoteIsReported() {
        val vm = NoteEditorViewModel(id = "gone", notes = repo(HttpStatusCode.OK, "[]"))
        assertTrue(vm.missing)
        assertIs<NoteEditorViewModel>(vm)
    }
}
