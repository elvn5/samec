package com.samec.app.ui.auth

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.samec.app.data.ApiClient
import com.samec.app.resources.Res
import com.samec.app.resources.error_bad_credentials
import com.samec.app.resources.error_email_taken
import com.samec.app.ui.UiError
import com.samec.app.ui.toUiError
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.jetbrains.compose.resources.StringResource

/** Sign-in, sign-up and password reset requests. Success of the first two flips ApiClient.signedIn. */
class AuthViewModel(private val api: ApiClient) : ViewModel() {
    data class State(
        val busy: Boolean = false,
        val error: UiError? = null,
        /** Email a reset link was requested for. */
        val resetRequestedFor: String? = null,
    )

    private val _state = MutableStateFlow(State())
    val state: StateFlow<State> = _state.asStateFlow()

    fun login(email: String, password: String) =
        submit(mapOf(401 to Res.string.error_bad_credentials)) { api.login(email, password) }

    fun register(email: String, password: String, name: String) =
        submit(mapOf(409 to Res.string.error_email_taken)) { api.register(email, password, name) }

    fun requestPasswordReset(email: String) = submit {
        api.forgotPassword(email)
        _state.update { it.copy(resetRequestedFor = email.trim()) }
    }

    fun dismissError() = _state.update { it.copy(error = null) }

    private fun submit(overrides: Map<Int, StringResource> = emptyMap(), block: suspend () -> Unit) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true, error = null) }
        viewModelScope.launch {
            val error = runCatching { block() }.exceptionOrNull()?.toUiError(overrides)
            _state.update { it.copy(busy = false, error = error) }
        }
    }
}
