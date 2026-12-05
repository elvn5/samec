package com.samec.app

/** Local-dev API address reachable from the emulator/simulator. */
expect fun platformDefaultApiBaseUrl(): String

val apiBaseUrl: String
    get() = AppBuildConfig.API_BASE_URL.ifEmpty { platformDefaultApiBaseUrl() }
