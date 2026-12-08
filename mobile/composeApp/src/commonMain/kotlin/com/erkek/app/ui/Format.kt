package com.erkek.app.ui

import kotlinx.datetime.TimeZone
import kotlinx.datetime.toLocalDateTime
import kotlin.time.ExperimentalTime
import kotlin.time.Instant

/** "2026-12-05T14:45:58.16Z" -> "05.12.2026 17:45" in the device time zone. */
@OptIn(ExperimentalTime::class)
fun formatTimestamp(iso: String): String = runCatching {
    val t = Instant.parse(iso).toLocalDateTime(TimeZone.currentSystemDefault())
    fun Int.two() = toString().padStart(2, '0')
    "${t.day.two()}.${t.month.ordinal.plus(1).two()}.${t.year} ${t.hour.two()}:${t.minute.two()}"
}.getOrDefault(iso)

/** Short device label from a User-Agent; null means "unknown device". */
fun describeUserAgent(ua: String): DeviceLabel {
    if (ua.isBlank()) return DeviceLabel.Unknown
    Regex("""erkek-mobile/\S+\s*\(([^)]*)\)""").find(ua)?.let { m ->
        return DeviceLabel.App(m.groupValues[1].split(';').map { it.trim() }.filter { it.isNotEmpty() }.reversed().joinToString(", "))
    }
    if (ua.startsWith("erkek-mobile") || ua.contains("ktor", ignoreCase = true)) return DeviceLabel.App("")
    val browser = when {
        "Edg/" in ua -> "Edge"
        "OPR/" in ua -> "Opera"
        "Firefox/" in ua -> "Firefox"
        "Chrome/" in ua -> "Chrome"
        "Safari/" in ua -> "Safari"
        else -> ""
    }
    val os = when {
        "Android" in ua -> "Android"
        "iPhone" in ua || "iPad" in ua -> "iOS"
        "Windows" in ua -> "Windows"
        "Mac OS X" in ua || "Macintosh" in ua -> "macOS"
        "Linux" in ua -> "Linux"
        else -> ""
    }
    return DeviceLabel.Browser(listOf(browser, os).filter { it.isNotEmpty() }.joinToString(" · ").ifEmpty { ua.take(60) })
}

sealed interface DeviceLabel {
    data object Unknown : DeviceLabel
    /** The mobile app; [details] is e.g. "Pixel 7, Android 15". */
    data class App(val details: String) : DeviceLabel
    data class Browser(val name: String) : DeviceLabel
}
