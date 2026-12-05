package com.samec.app.data

import com.russhwolf.settings.Settings

/** Persists the JWT (SharedPreferences on Android, NSUserDefaults on iOS). */
class SessionStore(private val settings: Settings = Settings()) {
    var token: String?
        get() = settings.getStringOrNull(KEY_TOKEN)
        set(value) {
            if (value == null) settings.remove(KEY_TOKEN) else settings.putString(KEY_TOKEN, value)
        }

    private companion object {
        const val KEY_TOKEN = "auth.token"
    }
}
