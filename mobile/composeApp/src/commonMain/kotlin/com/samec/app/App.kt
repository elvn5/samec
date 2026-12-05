package com.samec.app

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import com.samec.app.data.ApiClient
import com.samec.app.data.ApiException
import com.samec.app.data.Note
import com.samec.app.data.SessionStore
import com.samec.app.data.User
import kotlinx.coroutines.launch

@Composable
fun App() {
    val session = remember { SessionStore() }
    var token by remember { mutableStateOf(session.token) }
    val api = remember { ApiClient(apiBaseUrl, tokenProvider = { session.token }) }

    val scheme = if (isSystemInDarkTheme()) darkColorScheme() else lightColorScheme()
    MaterialTheme(colorScheme = scheme) {
        Surface(modifier = Modifier.fillMaxSize()) {
            Column(Modifier.safeDrawingPadding().padding(16.dp)) {
                if (token == null) {
                    AuthScreen(api) { newToken ->
                        session.token = newToken
                        token = newToken
                    }
                } else {
                    NotesScreen(api) {
                        session.token = null
                        token = null
                    }
                }
            }
        }
    }
}

private fun Throwable.userMessage(): String = when (this) {
    is ApiException -> message ?: "Error $status"
    else -> "Network error: ${message ?: this::class.simpleName}"
}

@Composable
private fun AuthScreen(api: ApiClient, onAuthenticated: (String) -> Unit) {
    val scope = rememberCoroutineScope()
    var registerMode by remember { mutableStateOf(false) }
    var name by remember { mutableStateOf("") }
    var email by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }

    Column(
        modifier = Modifier.fillMaxSize(),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Column(Modifier.widthIn(max = 400.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(if (registerMode) "Create account" else "Sign in", style = MaterialTheme.typography.headlineMedium)
            if (registerMode) {
                OutlinedTextField(name, { name = it }, label = { Text("Name") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            }
            OutlinedTextField(
                email, { email = it }, label = { Text("Email") }, singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                password, { password = it }, label = { Text("Password") }, singleLine = true,
                visualTransformation = PasswordVisualTransformation(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                modifier = Modifier.fillMaxWidth(),
            )
            error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(
                enabled = !busy && email.isNotBlank() && password.isNotBlank(),
                modifier = Modifier.fillMaxWidth(),
                onClick = {
                    busy = true
                    error = null
                    scope.launch {
                        try {
                            val r = if (registerMode) api.register(email, password, name) else api.login(email, password)
                            onAuthenticated(r.token)
                        } catch (e: Throwable) {
                            error = e.userMessage()
                        } finally {
                            busy = false
                        }
                    }
                },
            ) { Text(if (registerMode) "Sign up" else "Sign in") }
            TextButton(onClick = { registerMode = !registerMode }, modifier = Modifier.fillMaxWidth()) {
                Text(if (registerMode) "I already have an account" else "Create an account")
            }
        }
    }
}

@Composable
private fun NotesScreen(api: ApiClient, onLogout: () -> Unit) {
    val scope = rememberCoroutineScope()
    val notes = remember { mutableStateListOf<Note>() }
    var user by remember { mutableStateOf<User?>(null) }
    var title by remember { mutableStateOf("") }
    var body by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }

    LaunchedEffect(Unit) {
        try {
            user = api.me()
            notes.clear()
            notes.addAll(api.notes())
        } catch (e: ApiException) {
            if (e.status == 401) onLogout() else error = e.userMessage()
        } catch (e: Throwable) {
            error = e.userMessage()
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(user?.let { it.name.ifBlank { it.email } } ?: "…", style = MaterialTheme.typography.titleLarge)
            Spacer(Modifier.weight(1f))
            TextButton(onClick = onLogout) { Text("Sign out") }
        }
        OutlinedTextField(title, { title = it }, label = { Text("Title") }, singleLine = true, modifier = Modifier.fillMaxWidth())
        OutlinedTextField(body, { body = it }, label = { Text("Text") }, modifier = Modifier.fillMaxWidth())
        Button(
            enabled = title.isNotBlank(),
            onClick = {
                scope.launch {
                    try {
                        notes.add(0, api.createNote(title, body))
                        title = ""
                        body = ""
                    } catch (e: Throwable) {
                        error = e.userMessage()
                    }
                }
            },
        ) { Text("Add note") }
        error?.let { Text(it, color = MaterialTheme.colorScheme.error) }

        LazyColumn(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            items(notes, key = { it.id }) { note ->
                Card(Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(12.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(note.title, style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f))
                            TextButton(onClick = {
                                scope.launch {
                                    runCatching { api.deleteNote(note.id) }
                                        .onSuccess { notes.remove(note) }
                                        .onFailure { error = it.userMessage() }
                                }
                            }) { Text("Delete") }
                        }
                        if (note.body.isNotBlank()) Text(note.body)
                    }
                }
            }
        }
    }
}
