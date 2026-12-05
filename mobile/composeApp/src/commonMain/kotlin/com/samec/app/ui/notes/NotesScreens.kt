package com.samec.app.ui.notes

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.samec.app.data.Note
import com.samec.app.resources.Res
import com.samec.app.resources.action_back
import com.samec.app.resources.action_cancel
import com.samec.app.resources.action_delete
import com.samec.app.resources.action_retry
import com.samec.app.resources.action_save
import com.samec.app.resources.editor_delete_text
import com.samec.app.resources.editor_delete_title
import com.samec.app.resources.editor_edit
import com.samec.app.resources.editor_new
import com.samec.app.resources.editor_not_found
import com.samec.app.resources.field_note_text
import com.samec.app.resources.field_title
import com.samec.app.resources.notes_empty_text
import com.samec.app.resources.notes_empty_title
import com.samec.app.resources.notes_new
import com.samec.app.resources.notes_title
import com.samec.app.resources.notes_verify_banner
import com.samec.app.resources.notes_verify_resend
import com.samec.app.resources.notes_verify_sent
import com.samec.app.ui.CenteredMessage
import com.samec.app.ui.ErrorText
import com.samec.app.ui.formatTimestamp
import com.samec.app.ui.resolve
import com.samec.app.ui.text
import org.jetbrains.compose.resources.stringResource

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun NotesScreen(vm: NotesViewModel, onOpen: (Note) -> Unit, onCreate: () -> Unit, bottomBar: @Composable () -> Unit) {
    val notes by vm.notes.collectAsStateWithLifecycle()
    val user by vm.user.collectAsStateWithLifecycle()
    val refreshing by vm.refreshing.collectAsStateWithLifecycle()
    val error by vm.error.collectAsStateWithLifecycle()
    val verificationSent by vm.verificationSent.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }

    // With notes on screen, errors go to a snackbar; with nothing loaded they take the whole screen.
    LaunchedEffect(error) {
        val e = error
        if (e != null && notes != null) snackbar.showSnackbar(e.resolve())
    }

    Scaffold(
        topBar = { TopAppBar(title = { Text(stringResource(Res.string.notes_title)) }) },
        bottomBar = bottomBar,
        snackbarHost = { SnackbarHost(snackbar) },
        floatingActionButton = {
            FloatingActionButton(onClick = onCreate) { Icon(Icons.Filled.Add, stringResource(Res.string.notes_new)) }
        },
    ) { padding ->
        PullToRefreshBox(
            isRefreshing = refreshing && notes != null,
            onRefresh = vm::refresh,
            modifier = Modifier.padding(padding).consumeWindowInsets(padding).fillMaxSize(),
        ) {
            val list = notes
            when {
                list == null && error != null -> CenteredMessage(error!!.text(), action = {
                    TextButton(onClick = vm::refresh) { Text(stringResource(Res.string.action_retry)) }
                })
                list == null -> CircularProgressIndicator(Modifier.align(Alignment.Center))
                else -> LazyColumn(
                    contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 88.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp),
                    modifier = Modifier.fillMaxSize(),
                ) {
                    val u = user
                    if (u != null && u.emailVerifiedAt == null) {
                        item(key = "verify") {
                            VerifyEmailBanner(u.email, verificationSent, vm::resendVerification)
                        }
                    }
                    if (list.isEmpty()) {
                        item(key = "empty") {
                            CenteredMessage(stringResource(Res.string.notes_empty_title), stringResource(Res.string.notes_empty_text))
                        }
                    }
                    items(list, key = { it.id }) { note -> NoteCard(note) { onOpen(note) } }
                }
            }
        }
    }
}

@Composable
private fun VerifyEmailBanner(email: String, sent: Boolean, onResend: () -> Unit) {
    Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer)) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(stringResource(Res.string.notes_verify_banner, email), style = MaterialTheme.typography.bodyMedium)
            if (sent) {
                Text(stringResource(Res.string.notes_verify_sent), style = MaterialTheme.typography.labelLarge)
            } else {
                Text(
                    stringResource(Res.string.notes_verify_resend),
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.clickable(onClick = onResend).padding(vertical = 4.dp),
                )
            }
        }
    }
}

@Composable
private fun NoteCard(note: Note, onClick: () -> Unit) {
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest),
    ) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(note.title, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (note.body.isNotBlank()) {
                Text(note.body, style = MaterialTheme.typography.bodyMedium, maxLines = 3, overflow = TextOverflow.Ellipsis)
            }
            Text(formatTimestamp(note.updatedAt), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun NoteEditorScreen(vm: NoteEditorViewModel, onClose: () -> Unit) {
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    LaunchedEffect(vm.finished) { if (vm.finished) onClose() }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(if (vm.isNew) Res.string.editor_new else Res.string.editor_edit)) },
                navigationIcon = {
                    IconButton(onClick = onClose) { Icon(Icons.AutoMirrored.Filled.ArrowBack, stringResource(Res.string.action_back)) }
                },
                actions = {
                    if (!vm.isNew && !vm.missing) {
                        IconButton(onClick = { confirmDelete = true }, enabled = !vm.busy) {
                            Icon(Icons.Filled.Delete, stringResource(Res.string.action_delete))
                        }
                    }
                    if (!vm.missing) {
                        IconButton(onClick = vm::save, enabled = vm.canSave) {
                            if (vm.busy) CircularProgressIndicator(Modifier.width(20.dp), strokeWidth = 2.dp)
                            else Icon(Icons.Filled.Check, stringResource(Res.string.action_save))
                        }
                    }
                },
            )
        },
    ) { padding ->
        if (vm.missing) {
            Column(Modifier.padding(padding)) { CenteredMessage(stringResource(Res.string.editor_not_found)) }
            return@Scaffold
        }
        Column(
            Modifier.padding(padding).consumeWindowInsets(padding).imePadding().fillMaxSize()
                .verticalScroll(rememberScrollState()).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            OutlinedTextField(
                vm.title, { vm.title = it.take(200) }, label = { Text(stringResource(Res.string.field_title)) },
                singleLine = true, modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                vm.body, { vm.body = it.take(10_000) }, label = { Text(stringResource(Res.string.field_note_text)) },
                minLines = 8, modifier = Modifier.fillMaxWidth(),
            )
            ErrorText(vm.error)
        }
    }

    if (confirmDelete) {
        AlertDialog(
            onDismissRequest = { confirmDelete = false },
            title = { Text(stringResource(Res.string.editor_delete_title)) },
            text = { Text(stringResource(Res.string.editor_delete_text)) },
            confirmButton = {
                TextButton(onClick = { confirmDelete = false; vm.delete() }) {
                    Text(stringResource(Res.string.action_delete), color = MaterialTheme.colorScheme.error)
                }
            },
            dismissButton = { TextButton(onClick = { confirmDelete = false }) { Text(stringResource(Res.string.action_cancel)) } },
        )
    }
}
