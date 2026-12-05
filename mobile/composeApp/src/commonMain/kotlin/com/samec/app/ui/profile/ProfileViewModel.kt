package com.samec.app.ui.profile

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.samec.app.data.AppContainer
import com.samec.app.data.Session
import com.samec.app.data.TelegramLink
import com.samec.app.data.User
import com.samec.app.resources.Res
import com.samec.app.resources.error_wrong_password
import com.samec.app.resources.profile_device_signed_out
import com.samec.app.resources.profile_name_saved
import com.samec.app.resources.profile_others_signed_out
import com.samec.app.resources.profile_password_changed
import com.samec.app.ui.UiError
import com.samec.app.ui.toUiError
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

class ProfileViewModel(private val container: AppContainer) : ViewModel() {
    data class State(
        val sessions: List<Session>? = null,
        val telegramLink: TelegramLink? = null,
        val busy: Set<Action> = emptySet(),
        val passwordError: UiError? = null,
        /** Incremented on a successful password change so the form can reset itself. */
        val passwordChanges: Int = 0,
    )

    enum class Action { Name, Password, Sessions, Telegram }

    val user: StateFlow<User?> = container.account.user

    private val _state = MutableStateFlow(State())
    val state: StateFlow<State> = _state.asStateFlow()

    private val _messages = Channel<UiError>(Channel.BUFFERED)

    /** One-off messages for a snackbar. */
    val messages: Flow<UiError> = _messages.receiveAsFlow()

    init {
        load()
    }

    fun load() {
        task(Action.Sessions) {
            if (user.value == null) container.account.refresh()
            val sessions = container.api.sessions().currentFirst()
            _state.update { it.copy(sessions = sessions) }
        }
    }

    fun saveName(name: String) = task(Action.Name, done = Res.string.profile_name_saved) {
        container.account.updateName(name)
    }

    fun changePassword(current: String, new: String) {
        _state.update { it.copy(passwordError = null) }
        task(Action.Password, done = Res.string.profile_password_changed, onError = { e ->
            _state.update { it.copy(passwordError = e.toUiError(mapOf(401 to Res.string.error_wrong_password, 400 to Res.string.error_wrong_password))) }
        }) {
            container.api.changePassword(current, new)
            _state.update { it.copy(passwordChanges = it.passwordChanges + 1) }
            reloadSessions()
        }
    }

    fun revokeSession(id: String) = task(Action.Sessions, done = Res.string.profile_device_signed_out) {
        container.api.revokeSession(id)
        _state.update { s -> s.copy(sessions = s.sessions?.filterNot { it.id == id }) }
    }

    fun revokeOtherSessions() = task(Action.Sessions, done = Res.string.profile_others_signed_out) {
        container.api.revokeOtherSessions()
        _state.update { s -> s.copy(sessions = s.sessions?.filter { it.current }) }
    }

    fun linkTelegram() = task(Action.Telegram) {
        val link = container.api.createTelegramLink()
        _state.update { it.copy(telegramLink = link) }
    }

    fun telegramLinked() = task(Action.Telegram) {
        container.account.refresh()
        _state.update { it.copy(telegramLink = null) }
    }

    fun unlinkTelegram() = task(Action.Telegram) {
        container.api.unlinkTelegram()
        container.account.refresh()
    }

    /** Signs out at once; the session is revoked on the server in the background. */
    fun signOut() = container.signOut()

    private suspend fun reloadSessions() {
        runCatching { container.api.sessions().currentFirst() }.onSuccess { s -> _state.update { it.copy(sessions = s) } }
    }

    private fun task(
        action: Action,
        done: org.jetbrains.compose.resources.StringResource? = null,
        onError: ((Throwable) -> Unit)? = null,
        block: suspend () -> Unit,
    ) {
        if (action in _state.value.busy) return
        _state.update { it.copy(busy = it.busy + action) }
        viewModelScope.launch {
            runCatching { block() }
                .onSuccess { done?.let { _messages.send(UiError.Localized(it)) } }
                .onFailure { e -> if (onError != null) onError(e) else _messages.send(e.toUiError()) }
            _state.update { it.copy(busy = it.busy - action) }
        }
    }
}

/** This device on top, then the most recently active. */
internal fun List<Session>.currentFirst(): List<Session> =
    sortedWith(compareByDescending<Session> { it.current }.thenByDescending { it.lastUsedAt })
