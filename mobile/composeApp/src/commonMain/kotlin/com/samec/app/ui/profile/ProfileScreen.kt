package com.samec.app.ui.profile

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ExitToApp
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.samec.app.data.Session
import com.samec.app.resources.Res
import com.samec.app.resources.action_cancel
import com.samec.app.resources.action_save
import com.samec.app.resources.action_sign_out
import com.samec.app.resources.field_current_password
import com.samec.app.resources.field_name
import com.samec.app.resources.field_new_password
import com.samec.app.resources.hint_password_length
import com.samec.app.resources.profile_account
import com.samec.app.resources.profile_change_password
import com.samec.app.resources.profile_device_meta
import com.samec.app.resources.profile_devices
import com.samec.app.resources.profile_email_unverified
import com.samec.app.resources.profile_email_verified
import com.samec.app.resources.profile_mobile_app
import com.samec.app.resources.profile_password
import com.samec.app.resources.profile_password_hint
import com.samec.app.resources.profile_sign_out_device
import com.samec.app.resources.profile_sign_out_others
import com.samec.app.resources.profile_sign_out_text
import com.samec.app.resources.profile_sign_out_title
import com.samec.app.resources.profile_telegram
import com.samec.app.resources.profile_telegram_code
import com.samec.app.resources.profile_telegram_done
import com.samec.app.resources.profile_telegram_expires
import com.samec.app.resources.profile_telegram_hint
import com.samec.app.resources.profile_telegram_link
import com.samec.app.resources.profile_telegram_linked
import com.samec.app.resources.profile_telegram_linked_plain
import com.samec.app.resources.profile_telegram_open
import com.samec.app.resources.profile_telegram_unlink
import com.samec.app.resources.profile_this_device
import com.samec.app.resources.profile_title
import com.samec.app.resources.profile_unknown_device
import com.samec.app.resources.profile_version
import com.samec.app.ui.DeviceLabel
import com.samec.app.ui.ErrorText
import com.samec.app.ui.PasswordField
import com.samec.app.ui.PrimaryButton
import com.samec.app.ui.describeUserAgent
import com.samec.app.ui.formatTimestamp
import com.samec.app.ui.profile.ProfileViewModel.Action
import com.samec.app.ui.resolve
import org.jetbrains.compose.resources.stringResource

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ProfileScreen(vm: ProfileViewModel, appVersion: String, bottomBar: @Composable () -> Unit) {
    val user by vm.user.collectAsStateWithLifecycle()
    val state by vm.state.collectAsStateWithLifecycle()
    val snackbar = remember { SnackbarHostState() }
    var confirmSignOut by rememberSaveable { mutableStateOf(false) }

    LaunchedEffect(vm) { vm.messages.collect { snackbar.showSnackbar(it.resolve()) } }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(Res.string.profile_title)) },
                actions = {
                    IconButton(onClick = { confirmSignOut = true }) {
                        Icon(Icons.AutoMirrored.Filled.ExitToApp, stringResource(Res.string.action_sign_out))
                    }
                },
            )
        },
        bottomBar = bottomBar,
        snackbarHost = { SnackbarHost(snackbar) },
    ) { padding ->
        Column(
            Modifier.padding(padding).consumeWindowInsets(padding).imePadding().fillMaxSize()
                .verticalScroll(rememberScrollState()).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            val u = user
            if (u == null) {
                CircularProgressIndicator(Modifier.align(Alignment.CenterHorizontally))
                return@Column
            }

            Section(stringResource(Res.string.profile_account)) {
                Text(u.email, style = MaterialTheme.typography.bodyLarge)
                Text(
                    stringResource(if (u.emailVerifiedAt != null) Res.string.profile_email_verified else Res.string.profile_email_unverified),
                    style = MaterialTheme.typography.bodySmall,
                    color = if (u.emailVerifiedAt != null) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.error,
                )
                var name by rememberSaveable(u.name) { mutableStateOf(u.name) }
                OutlinedTextField(
                    name, { name = it.take(100) }, label = { Text(stringResource(Res.string.field_name)) },
                    singleLine = true, modifier = Modifier.fillMaxWidth(),
                )
                if (name.trim() != u.name) {
                    PrimaryButton(stringResource(Res.string.action_save), { vm.saveName(name) }, busy = Action.Name in state.busy)
                }
            }

            PasswordSection(state, vm::changePassword)

            Section(stringResource(Res.string.profile_devices)) {
                val sessions = state.sessions
                if (sessions == null) {
                    CircularProgressIndicator(Modifier.align(Alignment.CenterHorizontally))
                } else {
                    sessions.forEachIndexed { i, s ->
                        if (i > 0) HorizontalDivider()
                        DeviceRow(s, busy = Action.Sessions in state.busy) { vm.revokeSession(s.id) }
                    }
                    if (sessions.size > 1) {
                        OutlinedButton(
                            onClick = vm::revokeOtherSessions, enabled = Action.Sessions !in state.busy,
                            modifier = Modifier.fillMaxWidth(),
                        ) { Text(stringResource(Res.string.profile_sign_out_others)) }
                    }
                }
            }

            TelegramSection(
                linkedAs = u.telegramChatId?.let { u.telegramUsername?.let { "@$it" } ?: "" },
                state = state,
                onLink = vm::linkTelegram,
                onLinked = vm::telegramLinked,
                onUnlink = vm::unlinkTelegram,
            )

            Text(
                stringResource(Res.string.profile_version, appVersion),
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.align(Alignment.CenterHorizontally),
            )
        }
    }

    if (confirmSignOut) {
        AlertDialog(
            onDismissRequest = { confirmSignOut = false },
            title = { Text(stringResource(Res.string.profile_sign_out_title)) },
            text = { Text(stringResource(Res.string.profile_sign_out_text)) },
            confirmButton = {
                TextButton(onClick = { confirmSignOut = false; vm.signOut() }) { Text(stringResource(Res.string.action_sign_out)) }
            },
            dismissButton = { TextButton(onClick = { confirmSignOut = false }) { Text(stringResource(Res.string.action_cancel)) } },
        )
    }
}

@Composable
private fun Section(title: String, content: @Composable androidx.compose.foundation.layout.ColumnScope.() -> Unit) {
    Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest)) {
        Column(Modifier.fillMaxWidth().padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(title, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
            content()
        }
    }
}

@Composable
private fun PasswordSection(state: ProfileViewModel.State, onChange: (String, String) -> Unit) {
    var open by rememberSaveable(state.passwordChanges) { mutableStateOf(false) }
    var current by rememberSaveable(state.passwordChanges) { mutableStateOf("") }
    var new by rememberSaveable(state.passwordChanges) { mutableStateOf("") }
    val valid = current.isNotEmpty() && new.length in 8..72

    Section(stringResource(Res.string.profile_password)) {
        if (!open) {
            OutlinedButton(onClick = { open = true }, modifier = Modifier.fillMaxWidth()) {
                Text(stringResource(Res.string.profile_change_password))
            }
            return@Section
        }
        PasswordField(current, { current = it }, stringResource(Res.string.field_current_password), imeAction = ImeAction.Next)
        PasswordField(
            new, { new = it }, stringResource(Res.string.field_new_password),
            supporting = stringResource(Res.string.hint_password_length),
            isError = new.isNotEmpty() && new.length !in 8..72,
            onDone = { if (valid) onChange(current, new) },
        )
        Text(stringResource(Res.string.profile_password_hint), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        ErrorText(state.passwordError)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            TextButton(onClick = { open = false; current = ""; new = "" }) { Text(stringResource(Res.string.action_cancel)) }
            PrimaryButton(
                stringResource(Res.string.profile_change_password), { onChange(current, new) },
                enabled = valid, busy = Action.Password in state.busy, modifier = Modifier.weight(1f),
            )
        }
    }
}

@Composable
private fun DeviceRow(session: Session, busy: Boolean, onRevoke: () -> Unit) {
    val name = when (val label = describeUserAgent(session.userAgent)) {
        DeviceLabel.Unknown -> stringResource(Res.string.profile_unknown_device)
        is DeviceLabel.App -> stringResource(Res.string.profile_mobile_app) + label.details.takeIf { it.isNotEmpty() }?.let { " · $it" }.orEmpty()
        is DeviceLabel.Browser -> label.name
    }
    Row(Modifier.fillMaxWidth().padding(vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(name, style = MaterialTheme.typography.bodyLarge)
            if (session.current) {
                Surface(color = MaterialTheme.colorScheme.primaryContainer, shape = MaterialTheme.shapes.small) {
                    Text(
                        stringResource(Res.string.profile_this_device),
                        style = MaterialTheme.typography.labelMedium,
                        color = MaterialTheme.colorScheme.onPrimaryContainer,
                        modifier = Modifier.padding(horizontal = 8.dp, vertical = 2.dp),
                    )
                }
            }
            Text(
                stringResource(Res.string.profile_device_meta, session.ip.ifBlank { "—" }, formatTimestamp(session.lastUsedAt)),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        if (!session.current) {
            TextButton(onClick = onRevoke, enabled = !busy) { Text(stringResource(Res.string.profile_sign_out_device)) }
        }
    }
}

@Composable
private fun TelegramSection(
    linkedAs: String?,
    state: ProfileViewModel.State,
    onLink: () -> Unit,
    onLinked: () -> Unit,
    onUnlink: () -> Unit,
) {
    val busy = Action.Telegram in state.busy
    val uriHandler = LocalUriHandler.current
    Section(stringResource(Res.string.profile_telegram)) {
        val link = state.telegramLink
        when {
            linkedAs != null -> {
                Text(if (linkedAs.isEmpty()) stringResource(Res.string.profile_telegram_linked_plain) else stringResource(Res.string.profile_telegram_linked, linkedAs))
                OutlinedButton(onClick = onUnlink, enabled = !busy, modifier = Modifier.fillMaxWidth()) {
                    Text(stringResource(Res.string.profile_telegram_unlink))
                }
            }
            link != null -> {
                val url = link.url
                if (url != null) {
                    PrimaryButton(stringResource(Res.string.profile_telegram_open), { uriHandler.openUri(url) })
                } else {
                    Text(stringResource(Res.string.profile_telegram_code, link.code))
                }
                Text(
                    stringResource(Res.string.profile_telegram_expires, link.expiresIn / 60),
                    style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                OutlinedButton(onClick = onLinked, enabled = !busy, modifier = Modifier.fillMaxWidth()) {
                    Text(stringResource(Res.string.profile_telegram_done))
                }
            }
            else -> {
                Text(stringResource(Res.string.profile_telegram_hint), color = MaterialTheme.colorScheme.onSurfaceVariant)
                PrimaryButton(stringResource(Res.string.profile_telegram_link), onLink, busy = busy)
            }
        }
    }
}
