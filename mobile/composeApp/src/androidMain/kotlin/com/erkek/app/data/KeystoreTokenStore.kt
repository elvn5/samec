package com.erkek.app.data

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import android.util.Log
import androidx.core.content.edit
import kotlinx.serialization.json.Json
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Keeps the token pair in SharedPreferences, encrypted with AES-256-GCM under a key that lives in
 * the Android Keystore (never leaves secure hardware where available, not included in backups).
 * If the key is lost (e.g. the app data was restored to another device) the user signs in again.
 */
class KeystoreTokenStore(context: Context) : TokenStore {
    private val prefs = context.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

    @Volatile
    private var cache: Tokens? = null

    @Volatile
    private var loaded = false

    override var tokens: Tokens?
        get() {
            if (!loaded) {
                cache = read()
                loaded = true
            }
            return cache
        }
        set(value) {
            cache = value
            loaded = true
            if (value == null) {
                prefs.edit { remove(KEY_BLOB) }
            } else {
                prefs.edit { putString(KEY_BLOB, encrypt(Json.encodeToString(Tokens.serializer(), value))) }
            }
        }

    private fun read(): Tokens? {
        val blob = prefs.getString(KEY_BLOB, null) ?: return null
        return try {
            Json.decodeFromString(Tokens.serializer(), decrypt(blob))
        } catch (e: Exception) {
            Log.w(TAG, "Stored tokens are unreadable, signing out", e)
            prefs.edit { remove(KEY_BLOB) }
            null
        }
    }

    private fun key(): SecretKey {
        val keyStore = KeyStore.getInstance(ANDROID_KEYSTORE).apply { load(null) }
        (keyStore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, ANDROID_KEYSTORE)
        generator.init(
            KeyGenParameterSpec.Builder(KEY_ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .build(),
        )
        return generator.generateKey()
    }

    private fun encrypt(plain: String): String {
        val cipher = Cipher.getInstance(TRANSFORMATION).apply { init(Cipher.ENCRYPT_MODE, key()) }
        val sealed = cipher.iv + cipher.doFinal(plain.encodeToByteArray())
        return Base64.encodeToString(sealed, Base64.NO_WRAP)
    }

    private fun decrypt(encoded: String): String {
        val sealed = Base64.decode(encoded, Base64.NO_WRAP)
        val iv = sealed.copyOfRange(0, IV_BYTES)
        val cipher = Cipher.getInstance(TRANSFORMATION).apply {
            init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(TAG_BITS, iv))
        }
        return cipher.doFinal(sealed, IV_BYTES, sealed.size - IV_BYTES).decodeToString()
    }

    private companion object {
        const val TAG = "KeystoreTokenStore"
        const val PREFS = "erkek.secure"
        const val KEY_BLOB = "tokens"
        const val KEY_ALIAS = "erkek.tokens"
        const val ANDROID_KEYSTORE = "AndroidKeyStore"
        const val TRANSFORMATION = "AES/GCM/NoPadding"
        const val IV_BYTES = 12
        const val TAG_BITS = 128
    }
}
