package com.samec.app.data

import kotlinx.serialization.Serializable

@Serializable
data class User(
    val id: String,
    val email: String,
    val name: String = "",
    val role: String = "user",
    val emailVerifiedAt: String? = null,
    val telegramChatId: Long? = null,
    val telegramUsername: String? = null,
)

@Serializable
data class AuthResponse(
    val accessToken: String,
    val accessTokenExpiresAt: String,
    val refreshToken: String,
    val refreshTokenExpiresAt: String,
    val user: User,
)

/** The token pair kept between launches. The refresh token rotates on every use. */
@Serializable
data class Tokens(val accessToken: String, val refreshToken: String)

@Serializable
data class Note(
    val id: String,
    val title: String,
    val body: String = "",
    val createdAt: String,
)

@Serializable
internal data class LoginRequest(val email: String, val password: String)

@Serializable
internal data class RegisterRequest(val email: String, val password: String, val name: String)

@Serializable
internal data class RefreshRequest(val refreshToken: String)

@Serializable
internal data class NoteRequest(val title: String, val body: String)

@Serializable
internal data class ErrorBody(val error: String? = null)

class ApiException(val status: Int, message: String) : Exception(message)
