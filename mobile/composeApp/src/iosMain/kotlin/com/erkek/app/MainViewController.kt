package com.erkek.app

import androidx.compose.ui.window.ComposeUIViewController
import com.erkek.app.data.ApiClient
import com.erkek.app.data.AppContainer
import com.erkek.app.data.SettingsTokenStore
import platform.UIKit.UIViewController

// The iOS simulator shares the host's network, so localhost reaches the dev API.
private val container by lazy {
    val url = AppBuildConfig.API_BASE_URL.ifEmpty { "http://localhost:8080" }
    AppContainer(ApiClient(url, SettingsTokenStore(), userAgent = "erkek-mobile/1.0 (iOS)"))
}

@Suppress("FunctionName", "unused") // called from Swift
fun MainViewController(): UIViewController = ComposeUIViewController { App(container) }
