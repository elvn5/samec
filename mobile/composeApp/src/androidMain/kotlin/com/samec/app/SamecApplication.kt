package com.samec.app

import android.app.Application
import android.os.Build
import com.samec.app.data.ApiClient
import com.samec.app.data.AppContainer
import com.samec.app.data.KeystoreTokenStore

class SamecApplication : Application() {
    val container: AppContainer by lazy {
        val userAgent = "samec-mobile/${BuildConfig.VERSION_NAME} (Android ${Build.VERSION.RELEASE}; ${Build.MANUFACTURER} ${Build.MODEL})"
        AppContainer(ApiClient(BuildConfig.API_BASE_URL, KeystoreTokenStore(this), userAgent = userAgent))
    }
}
