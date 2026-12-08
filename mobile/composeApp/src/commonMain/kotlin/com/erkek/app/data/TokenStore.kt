package com.erkek.app.data

/** Where [ApiClient] keeps the token pair (Android: encrypted with a Keystore key). */
interface TokenStore {
    var tokens: Tokens?
}

/** In-memory store for tests and previews. */
class MemoryTokenStore(override var tokens: Tokens? = null) : TokenStore
