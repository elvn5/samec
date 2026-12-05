package com.samec.app.data

import com.russhwolf.settings.Settings

/** Where [ApiClient] keeps the token pair. */
interface TokenStore {
    var tokens: Tokens?
}

/** In-memory store for tests and previews. */
class MemoryTokenStore(override var tokens: Tokens? = null) : TokenStore

/** Persists the token pair (SharedPreferences on Android, NSUserDefaults on iOS). */
class SessionStore(private val settings: Settings = Settings()) : TokenStore {
    override var tokens: Tokens?
        get() {
            val access = settings.getStringOrNull(KEY_ACCESS) ?: return null
            val refresh = settings.getStringOrNull(KEY_REFRESH) ?: return null
            return Tokens(access, refresh)
        }
        set(value) {
            if (value == null) {
                settings.remove(KEY_ACCESS)
                settings.remove(KEY_REFRESH)
            } else {
                settings.putString(KEY_ACCESS, value.accessToken)
                settings.putString(KEY_REFRESH, value.refreshToken)
            }
        }

    init {
        settings.remove(LEGACY_KEY_TOKEN) // single-token format from before refresh tokens
    }

    private companion object {
        const val KEY_ACCESS = "auth.accessToken"
        const val KEY_REFRESH = "auth.refreshToken"
        const val LEGACY_KEY_TOKEN = "auth.token"
    }
}
