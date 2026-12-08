package com.erkek.app.ui.auth

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.erkek.app.resources.Res
import com.erkek.app.resources.action_back
import com.erkek.app.resources.action_sign_in
import com.erkek.app.resources.action_sign_up
import com.erkek.app.resources.field_email
import com.erkek.app.resources.field_name_optional
import com.erkek.app.resources.field_password
import com.erkek.app.resources.forgot_send
import com.erkek.app.resources.forgot_sent
import com.erkek.app.resources.forgot_subtitle
import com.erkek.app.resources.forgot_title
import com.erkek.app.resources.hint_email_invalid
import com.erkek.app.resources.hint_password_length
import com.erkek.app.resources.login_forgot
import com.erkek.app.resources.login_no_account
import com.erkek.app.resources.login_subtitle
import com.erkek.app.resources.login_title
import com.erkek.app.resources.register_have_account
import com.erkek.app.resources.register_title
import com.erkek.app.ui.EmailField
import com.erkek.app.ui.ErrorText
import com.erkek.app.ui.PasswordField
import com.erkek.app.ui.PrimaryButton
import com.erkek.app.ui.looksLikeEmail
import org.jetbrains.compose.resources.stringResource

@Composable
private fun AuthForm(title: String, subtitle: String? = null, content: @Composable () -> Unit) {
    Column(
        Modifier.fillMaxSize().safeDrawingPadding().imePadding().verticalScroll(rememberScrollState()).padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Column(Modifier.widthIn(max = 420.dp).fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(title, style = MaterialTheme.typography.headlineMedium)
            subtitle?.let { Text(it, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            content()
        }
    }
}

@Composable
fun LoginScreen(vm: AuthViewModel, onRegister: () -> Unit, onForgotPassword: (email: String) -> Unit) {
    val state by vm.state.collectAsStateWithLifecycle()
    var email by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    val canSubmit = email.looksLikeEmail() && password.isNotEmpty()
    val submit = { if (canSubmit) vm.login(email, password) }

    AuthForm(stringResource(Res.string.login_title), stringResource(Res.string.login_subtitle)) {
        EmailField(email, { email = it }, stringResource(Res.string.field_email))
        PasswordField(password, { password = it }, stringResource(Res.string.field_password), onDone = submit)
        ErrorText(state.error)
        PrimaryButton(stringResource(Res.string.action_sign_in), submit, enabled = canSubmit, busy = state.busy)
        TextButton(onClick = { onForgotPassword(email) }, Modifier.fillMaxWidth()) { Text(stringResource(Res.string.login_forgot)) }
        TextButton(onClick = onRegister, Modifier.fillMaxWidth()) { Text(stringResource(Res.string.login_no_account)) }
    }
}

@Composable
fun RegisterScreen(vm: AuthViewModel, onLogin: () -> Unit) {
    val state by vm.state.collectAsStateWithLifecycle()
    var name by rememberSaveable { mutableStateOf("") }
    var email by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    val emailOk = email.looksLikeEmail()
    val passwordOk = password.length in 8..72
    val submit = { if (emailOk && passwordOk) vm.register(email, password, name) }

    AuthForm(stringResource(Res.string.register_title)) {
        OutlinedTextField(
            name, { name = it }, label = { Text(stringResource(Res.string.field_name_optional)) }, singleLine = true,
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next), modifier = Modifier.fillMaxWidth(),
        )
        EmailField(
            email, { email = it }, stringResource(Res.string.field_email),
            error = if (email.isNotEmpty() && !emailOk) stringResource(Res.string.hint_email_invalid) else null,
        )
        PasswordField(
            password, { password = it }, stringResource(Res.string.field_password),
            supporting = stringResource(Res.string.hint_password_length),
            isError = password.isNotEmpty() && !passwordOk,
            onDone = submit,
        )
        ErrorText(state.error)
        PrimaryButton(stringResource(Res.string.action_sign_up), submit, enabled = emailOk && passwordOk, busy = state.busy)
        TextButton(onClick = onLogin, Modifier.fillMaxWidth()) { Text(stringResource(Res.string.register_have_account)) }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ForgotPasswordScreen(vm: AuthViewModel, initialEmail: String, onBack: () -> Unit) {
    val state by vm.state.collectAsStateWithLifecycle()
    var email by rememberSaveable { mutableStateOf(initialEmail) }

    Scaffold(
        topBar = {
            TopAppBar(
                title = {},
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, stringResource(Res.string.action_back))
                    }
                },
            )
        },
    ) { padding ->
        Column(Modifier.padding(padding).consumeWindowInsets(padding)) {
            AuthForm(stringResource(Res.string.forgot_title), stringResource(Res.string.forgot_subtitle)) {
                val sentTo = state.resetRequestedFor
                if (sentTo != null) {
                    Text(
                        stringResource(Res.string.forgot_sent, sentTo),
                        style = MaterialTheme.typography.bodyLarge,
                        textAlign = TextAlign.Start,
                    )
                    PrimaryButton(stringResource(Res.string.action_back), onBack)
                } else {
                    EmailField(email, { email = it }, stringResource(Res.string.field_email))
                    ErrorText(state.error)
                    PrimaryButton(
                        stringResource(Res.string.forgot_send), { vm.requestPasswordReset(email) },
                        enabled = email.looksLikeEmail(), busy = state.busy,
                    )
                }
            }
        }
    }
}
