package com.erkek.app.ui.notes

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.erkek.app.data.AppContainer
import com.erkek.app.data.Note
import com.erkek.app.data.NotesRepository
import com.erkek.app.data.User
import com.erkek.app.ui.UiError
import com.erkek.app.ui.toUiError
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

class NotesViewModel(private val container: AppContainer) : ViewModel() {
    val notes: StateFlow<List<Note>?> = container.notes.notes
    val user: StateFlow<User?> = container.account.user

    private val _refreshing = MutableStateFlow(false)
    val refreshing: StateFlow<Boolean> = _refreshing.asStateFlow()

    private val _error = MutableStateFlow<UiError?>(null)
    val error: StateFlow<UiError?> = _error.asStateFlow()

    private val _verificationSent = MutableStateFlow(false)
    val verificationSent: StateFlow<Boolean> = _verificationSent.asStateFlow()

    init {
        if (notes.value == null || user.value == null) refresh()
    }

    fun refresh() {
        if (_refreshing.value) return
        _refreshing.value = true
        viewModelScope.launch {
            _error.value = runCatching {
                coroutineScope {
                    launch { container.notes.refresh() }
                    launch { container.account.refresh() }
                }
            }.exceptionOrNull()?.toUiError()
            _refreshing.value = false
        }
    }

    fun resendVerification() {
        viewModelScope.launch {
            runCatching { container.api.resendVerification() }
                .onSuccess { _verificationSent.value = true }
                .onFailure { _error.value = it.toUiError() }
        }
    }
}

/** Create (id == null) or edit a note from [NotesRepository]. */
class NoteEditorViewModel(private val id: String?, private val notes: NotesRepository) : ViewModel() {
    private val original: Note? = id?.let(notes::find)

    /** Editing a note that is gone (deleted elsewhere, or process restarted before the list loaded). */
    val missing: Boolean = id != null && original == null

    var title by mutableStateOf(original?.title.orEmpty())
    var body by mutableStateOf(original?.body.orEmpty())
    var busy by mutableStateOf(false)
        private set
    var error by mutableStateOf<UiError?>(null)
        private set

    /** Set when the screen should close. */
    var finished by mutableStateOf(false)
        private set

    val isNew: Boolean get() = id == null
    val canSave: Boolean get() = title.isNotBlank() && title.length <= 200 && body.length <= 10_000 && !busy
    val hasChanges: Boolean get() = title != original?.title.orEmpty() || body != original?.body.orEmpty()

    fun save() {
        if (!canSave) return
        if (!hasChanges) {
            finished = true
            return
        }
        run { if (id == null) notes.create(title, body) else notes.update(id, title, body) }
    }

    fun delete() {
        if (id != null) run { notes.delete(id) }
    }

    private fun run(block: suspend () -> Unit) {
        busy = true
        error = null
        viewModelScope.launch {
            runCatching { block() }
                .onSuccess { finished = true }
                .onFailure { error = it.toUiError() }
            busy = false
        }
    }
}
