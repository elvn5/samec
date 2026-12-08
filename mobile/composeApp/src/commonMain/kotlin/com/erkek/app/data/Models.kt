package com.erkek.app.data

import kotlinx.serialization.Serializable

// Mirrors components.schemas in services/api/openapi/openapi.yaml.

@Serializable
data class User(
    val id: String,
    val email: String,
    val name: String = "",
    val role: String = "user",
    val emailVerifiedAt: String? = null,
    val telegramChatId: Long? = null,
    val telegramUsername: String? = null,
    val createdAt: String = "",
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
    val updatedAt: String = createdAt,
)

@Serializable
data class Session(
    val id: String,
    val userAgent: String = "",
    val ip: String = "",
    val createdAt: String,
    val lastUsedAt: String,
    val expiresAt: String,
    val current: Boolean = false,
)

@Serializable
data class TelegramLink(
    val code: String,
    val expiresIn: Int,
    val url: String? = null,
)

@Serializable
internal data class LoginRequest(val email: String, val password: String)

@Serializable
internal data class RegisterRequest(val email: String, val password: String, val name: String)

@Serializable
internal data class RefreshRequest(val refreshToken: String)

@Serializable
internal data class EmailRequest(val email: String)

@Serializable
internal data class UpdateMeRequest(val name: String)

@Serializable
internal data class ChangePasswordRequest(val currentPassword: String, val newPassword: String)

@Serializable
internal data class NoteRequest(val title: String, val body: String)

@Serializable
internal data class ErrorBody(val error: String? = null)

class ApiException(val status: Int, message: String) : Exception(message)
