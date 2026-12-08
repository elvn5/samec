package com.erkek.app.ui

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class FormatTest {
    @Test
    fun describesDevices() {
        assertEquals(
            DeviceLabel.App("Google Pixel 7, Android 15"),
            describeUserAgent("erkek-mobile/1.2.0 (Android 15; Google Pixel 7)"),
        )
        assertEquals(
            DeviceLabel.Browser("Chrome · Windows"),
            describeUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36"),
        )
        assertEquals(
            DeviceLabel.Browser("Safari · iOS"),
            describeUserAgent("Mozilla/5.0 (iPhone; CPU iPhone OS 18_0) AppleWebKit Version/18.0 Safari/604.1"),
        )
        assertEquals(DeviceLabel.App(""), describeUserAgent("erkek-mobile/1.0"))
        assertEquals(DeviceLabel.Unknown, describeUserAgent(""))
    }

    @Test
    fun formatsTimestampsAndFallsBackToInput() {
        assertTrue(Regex("""\d\d\.\d\d\.2026 \d\d:\d\d""").matches(formatTimestamp("2026-12-05T14:45:58.161669Z")))
        assertEquals("garbage", formatTimestamp("garbage"))
    }

    @Test
    fun validatesEmails() {
        assertTrue("a@b.co".looksLikeEmail())
        assertTrue(" a.b+c@mail.example.com ".looksLikeEmail())
        assertFalse("a@b".looksLikeEmail())
        assertFalse("not an email".looksLikeEmail())
    }
}
