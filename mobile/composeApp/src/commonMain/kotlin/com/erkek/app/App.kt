package com.erkek.app

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.foundation.layout.fillMaxSize
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import com.erkek.app.data.AppContainer
import com.erkek.app.resources.Res
import com.erkek.app.resources.tab_notes
import com.erkek.app.resources.tab_profile
import com.erkek.app.ui.ErkekTheme
import com.erkek.app.ui.auth.AuthViewModel
import com.erkek.app.ui.auth.ForgotPasswordScreen
import com.erkek.app.ui.auth.LoginScreen
import com.erkek.app.ui.auth.RegisterScreen
import com.erkek.app.ui.notes.NoteEditorScreen
import com.erkek.app.ui.notes.NoteEditorViewModel
import com.erkek.app.ui.notes.NotesScreen
import com.erkek.app.ui.notes.NotesViewModel
import com.erkek.app.ui.profile.ProfileScreen
import com.erkek.app.ui.profile.ProfileViewModel
import kotlinx.serialization.Serializable
import org.jetbrains.compose.resources.stringResource

@Serializable private data object LoginRoute
@Serializable private data object RegisterRoute
@Serializable private data class ForgotPasswordRoute(val email: String = "")
@Serializable private data object NotesRoute
@Serializable private data class NoteEditorRoute(val id: String? = null)
@Serializable private data object ProfileRoute

/**
 * Root composable. Signed-out and signed-in users get separate navigation graphs, so signing out
 * (or the server revoking the session) drops the whole signed-in back stack.
 */
@Composable
fun App(container: AppContainer, appVersion: String = "") {
    ErkekTheme {
        Surface(Modifier.fillMaxSize()) {
            val signedIn by container.api.signedIn.collectAsStateWithLifecycle()
            LaunchedEffect(signedIn) { if (!signedIn) container.clearUserData() }
            if (signedIn) MainGraph(container, appVersion) else AuthGraph(container)
        }
    }
}

@Composable
private fun AuthGraph(container: AppContainer) {
    val nav = rememberNavController()
    NavHost(nav, startDestination = LoginRoute) {
        composable<LoginRoute> {
            LoginScreen(
                viewModel { AuthViewModel(container.api) },
                onRegister = { nav.navigate(RegisterRoute) { launchSingleTop = true } },
                onForgotPassword = { nav.navigate(ForgotPasswordRoute(it)) },
            )
        }
        composable<RegisterRoute> {
            RegisterScreen(viewModel { AuthViewModel(container.api) }, onLogin = { nav.popBackStack() })
        }
        composable<ForgotPasswordRoute> { entry ->
            ForgotPasswordScreen(
                viewModel { AuthViewModel(container.api) },
                initialEmail = entry.toRoute<ForgotPasswordRoute>().email,
                onBack = { nav.popBackStack() },
            )
        }
    }
}

@Composable
private fun MainGraph(container: AppContainer, appVersion: String) {
    val nav = rememberNavController()
    val bottomBar: @Composable () -> Unit = { BottomBar(nav) }
    NavHost(nav, startDestination = NotesRoute) {
        composable<NotesRoute> {
            NotesScreen(
                viewModel { NotesViewModel(container) },
                onOpen = { nav.navigate(NoteEditorRoute(it.id)) },
                onCreate = { nav.navigate(NoteEditorRoute()) },
                bottomBar = bottomBar,
            )
        }
        composable<NoteEditorRoute> { entry ->
            val id = entry.toRoute<NoteEditorRoute>().id
            NoteEditorScreen(viewModel { NoteEditorViewModel(id, container.notes) }, onClose = { nav.popBackStack() })
        }
        composable<ProfileRoute> {
            ProfileScreen(viewModel { ProfileViewModel(container) }, appVersion, bottomBar)
        }
    }
}

@Composable
private fun BottomBar(nav: NavHostController) {
    val entry by nav.currentBackStackEntryAsState()
    val destination = entry?.destination
    NavigationBar {
        listOf(
            Triple(NotesRoute, Icons.AutoMirrored.Filled.List, Res.string.tab_notes),
            Triple(ProfileRoute, Icons.Filled.Person, Res.string.tab_profile),
        ).forEach { (route, icon, label) ->
            NavigationBarItem(
                selected = destination?.hasRoute(route::class) == true,
                onClick = {
                    nav.navigate(route) {
                        popUpTo(nav.graph.findStartDestination().id) { saveState = true }
                        launchSingleTop = true
                        restoreState = true
                    }
                },
                icon = { Icon(icon, contentDescription = null) },
                label = { Text(stringResource(label)) },
            )
        }
    }
}
