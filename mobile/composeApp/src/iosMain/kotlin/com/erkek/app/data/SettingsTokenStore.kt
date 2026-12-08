package com.erkek.app.data

import com.russhwolf.settings.Settings

/** NSUserDefaults-backed store. TODO(ios): move to the Keychain before an iOS release. */
class SettingsTokenStore(private val settings: Settings = Settings()) : TokenStore {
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

    private companion object {
        const val KEY_ACCESS = "auth.accessToken"
        const val KEY_REFRESH = "auth.refreshToken"
    }
}
