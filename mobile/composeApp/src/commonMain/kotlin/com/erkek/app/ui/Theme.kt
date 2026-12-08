package com.erkek.app.ui

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

// Same palette as the web app (web/projects/shared/styles/base.css).
private val LightColors = lightColorScheme(
    primary = Color(0xFF4F46E5),
    onPrimary = Color.White,
    primaryContainer = Color(0xFFE0E7FF),
    onPrimaryContainer = Color(0xFF1E1B4B),
    secondaryContainer = Color(0xFFE0E7FF),
    onSecondaryContainer = Color(0xFF1E1B4B),
    background = Color(0xFFF6F7FB),
    onBackground = Color(0xFF1C1D22),
    surface = Color(0xFFF6F7FB),
    onSurface = Color(0xFF1C1D22),
    surfaceContainerLowest = Color.White,
    surfaceContainerLow = Color.White,
    surfaceContainer = Color(0xFFF0F1F6),
    onSurfaceVariant = Color(0xFF6B7080),
    outlineVariant = Color(0xFFE3E5EC),
    error = Color(0xFFDC2626),
)

private val DarkColors = darkColorScheme(
    primary = Color(0xFF8B85F5),
    onPrimary = Color(0xFF14123D),
    primaryContainer = Color(0xFF2E2A7A),
    onPrimaryContainer = Color(0xFFE0E7FF),
    secondaryContainer = Color(0xFF2E2A7A),
    onSecondaryContainer = Color(0xFFE0E7FF),
    background = Color(0xFF111217),
    onBackground = Color(0xFFE8E9EE),
    surface = Color(0xFF111217),
    onSurface = Color(0xFFE8E9EE),
    surfaceContainerLowest = Color(0xFF16171D),
    surfaceContainerLow = Color(0xFF1B1D24),
    surfaceContainer = Color(0xFF1F2129),
    onSurfaceVariant = Color(0xFF9A9FB0),
    outlineVariant = Color(0xFF2C2F39),
    error = Color(0xFFF87171),
)

@Composable
fun ErkekTheme(content: @Composable () -> Unit) {
    MaterialTheme(colorScheme = if (isSystemInDarkTheme()) DarkColors else LightColors, content = content)
}
