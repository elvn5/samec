package com.samec.app.data

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** The signed-in user, shared by the screens that show or change it. */
class AccountRepository(private val api: ApiClient) {
    private val _user = MutableStateFlow<User?>(null)
    val user: StateFlow<User?> = _user.asStateFlow()

    suspend fun refresh(): User = api.me().also { _user.value = it }

    suspend fun updateName(name: String): User = api.updateName(name).also { _user.value = it }

    fun clear() {
        _user.value = null
    }
}

/** In-memory copy of the user's notes, so the list and the editor stay in sync. */
class NotesRepository(private val api: ApiClient) {
    private val _notes = MutableStateFlow<List<Note>?>(null)

    /** null until the first successful load. */
    val notes: StateFlow<List<Note>?> = _notes.asStateFlow()

    fun find(id: String): Note? = _notes.value?.firstOrNull { it.id == id }

    suspend fun refresh() {
        _notes.value = api.notes()
    }

    suspend fun create(title: String, body: String): Note =
        api.createNote(title, body).also { note -> _notes.update { listOf(note) + it.orEmpty() } }

    suspend fun update(id: String, title: String, body: String): Note =
        api.updateNote(id, title, body).also { note ->
            _notes.update { list -> list?.map { if (it.id == id) note else it } }
        }

    suspend fun delete(id: String) {
        api.deleteNote(id)
        _notes.update { list -> list?.filterNot { it.id == id } }
    }

    fun clear() {
        _notes.value = null
    }
}

/** Everything the UI needs, created once per process by the platform entry point. */
class AppContainer(val api: ApiClient) {
    val account = AccountRepository(api)
    val notes = NotesRepository(api)

    /** Outlives screens: used for work that must finish after the UI moved on (sign-out). */
    private val appScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)

    /** Shows the sign-in screen immediately; the server-side revoke continues in the background. */
    fun signOut() {
        appScope.launch(start = CoroutineStart.UNDISPATCHED) { api.logout() }
    }

    fun clearUserData() {
        account.clear()
        notes.clear()
    }
}
