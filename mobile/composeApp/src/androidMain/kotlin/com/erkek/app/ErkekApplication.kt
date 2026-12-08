package com.erkek.app

import android.app.Application
import android.os.Build
import com.erkek.app.data.ApiClient
import com.erkek.app.data.AppContainer
import com.erkek.app.data.KeystoreTokenStore

class ErkekApplication : Application() {
    val container: AppContainer by lazy {
        val userAgent = "erkek-mobile/${BuildConfig.VERSION_NAME} (Android ${Build.VERSION.RELEASE}; ${Build.MANUFACTURER} ${Build.MODEL})"
        AppContainer(ApiClient(BuildConfig.API_BASE_URL, KeystoreTokenStore(this), userAgent = userAgent))
    }
}
