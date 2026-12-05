package com.samec.app

// The iOS simulator shares the host's network, so localhost reaches the dev API.
actual fun platformDefaultApiBaseUrl(): String = "http://localhost:8080"
