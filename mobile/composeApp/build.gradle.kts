import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.kotlinMultiplatform)
    alias(libs.plugins.androidApplication)
    alias(libs.plugins.kotlinSerialization)
    alias(libs.plugins.composeMultiplatform)
    alias(libs.plugins.composeCompiler)
}

// ---- API URLs -------------------------------------------------------------------------------
// Android: one product flavor per backend (see android.productFlavors below).
// iOS: a single URL generated into iosMain (-Papi.baseUrl=...), empty = local dev API.
val stagingApiUrl: String = providers.gradleProperty("api.stagingUrl").getOrElse("https://staging.erkek.io")
val productionApiUrl: String = providers.gradleProperty("api.productionUrl").getOrElse("")
val iosApiBaseUrl: String = providers.gradleProperty("api.baseUrl").getOrElse("")

val generateIosBuildConfig by tasks.registering {
    val outputDir = layout.buildDirectory.dir("generated/buildconfig/ios")
    val url = iosApiBaseUrl
    inputs.property("apiBaseUrl", url)
    outputs.dir(outputDir)
    doLast {
        val file = outputDir.get().file("com/erkek/app/AppBuildConfig.kt").asFile
        file.parentFile.mkdirs()
        file.writeText(
            """
            |package com.erkek.app
            |
            |internal object AppBuildConfig {
            |    const val API_BASE_URL: String = "$url"
            |}
            |""".trimMargin()
        )
    }
}

kotlin {
    androidTarget {
        compilerOptions {
            jvmTarget.set(JvmTarget.JVM_17)
        }
    }

    listOf(iosArm64(), iosSimulatorArm64()).forEach { target ->
        target.binaries.framework {
            baseName = "ComposeApp"
            isStatic = true
        }
    }

    sourceSets {
        commonMain.dependencies {
            implementation(compose.runtime)
            implementation(compose.foundation)
            implementation(compose.material3)
            implementation(compose.ui)
            implementation(compose.components.resources)
            implementation(libs.material.icons.core)
            implementation(libs.jetbrains.lifecycle.viewmodel.compose)
            implementation(libs.jetbrains.lifecycle.runtime.compose)
            implementation(libs.jetbrains.navigation.compose)
            implementation(libs.kotlinx.coroutines.core)
            implementation(libs.kotlinx.serialization.json)
            implementation(libs.kotlinx.datetime)
            implementation(libs.ktor.client.core)
            implementation(libs.ktor.client.content.negotiation)
            implementation(libs.ktor.serialization.kotlinx.json)
        }
        androidMain.dependencies {
            implementation(libs.androidx.activity.compose)
            implementation(libs.androidx.core.splashscreen)
            implementation(libs.kotlinx.coroutines.android)
            implementation(libs.ktor.client.okhttp)
        }
        iosMain {
            kotlin.srcDir(generateIosBuildConfig)
            dependencies {
                implementation(libs.ktor.client.darwin)
                implementation(libs.multiplatform.settings)
            }
        }
        commonTest.dependencies {
            implementation(libs.kotlin.test)
            implementation(libs.kotlinx.coroutines.test)
            implementation(libs.ktor.client.mock)
        }
    }
}

compose.resources {
    publicResClass = false
    packageOfResClass = "com.erkek.app.resources"
    generateResClass = always
}

android {
    namespace = "com.erkek.app"
    compileSdk = libs.versions.android.compileSdk.get().toInt()

    defaultConfig {
        applicationId = "com.erkek.app"
        minSdk = libs.versions.android.minSdk.get().toInt()
        targetSdk = libs.versions.android.targetSdk.get().toInt()
        versionCode = providers.gradleProperty("versionCode").getOrElse("1").toInt()
        versionName = providers.gradleProperty("versionName").getOrElse("0.1.0")
    }

    buildFeatures {
        buildConfig = true
    }

    // local: dev API on the host machine (emulator sees it as 10.0.2.2), cleartext allowed.
    // staging / production: HTTPS backends; different applicationIds, so both can be installed.
    flavorDimensions += "backend"
    productFlavors {
        create("local") {
            dimension = "backend"
            applicationIdSuffix = ".local"
            versionNameSuffix = "-local"
            buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8080\"")
            resValue("string", "app_name", "Erkek Local")
        }
        create("staging") {
            dimension = "backend"
            applicationIdSuffix = ".staging"
            versionNameSuffix = "-staging"
            buildConfigField("String", "API_BASE_URL", "\"$stagingApiUrl\"")
            resValue("string", "app_name", "Erkek Staging")
        }
        create("production") {
            dimension = "backend"
            buildConfigField("String", "API_BASE_URL", "\"$productionApiUrl\"")
            resValue("string", "app_name", "Erkek")
        }
    }

    // Release signing from the environment (CI secrets, see README). Without it release builds are unsigned.
    val keystorePath = System.getenv("ANDROID_KEYSTORE_PATH")
    signingConfigs {
        if (keystorePath != null) {
            create("release") {
                storeFile = file(keystorePath)
                storePassword = System.getenv("ANDROID_KEYSTORE_PASSWORD")
                keyAlias = System.getenv("ANDROID_KEY_ALIAS")
                keyPassword = System.getenv("ANDROID_KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        getByName("debug") {
            applicationIdSuffix = ".debug"
        }
        getByName("release") {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            if (keystorePath != null) signingConfig = signingConfigs.getByName("release")
        }
    }

    lint {
        // Dependency upgrades are done deliberately, not flagged on every build (and the check needs the network).
        disable += setOf("NewerVersionAvailable", "GradleDependency", "AndroidGradlePluginVersion")
        abortOnError = true
    }

    packaging {
        resources.excludes += "/META-INF/{AL2.0,LGPL2.1}"
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

// A production build without a backend URL would ship an app that cannot connect.
tasks.matching { it.name.startsWith("assembleProduction") || it.name.startsWith("bundleProduction") }.configureEach {
    // Local copy: the configuration cache cannot serialize references to script-level vals.
    val url = productionApiUrl
    doFirst {
        check(url.startsWith("https://")) {
            "Set the production API URL: -Papi.productionUrl=https://your-domain"
        }
    }
}
