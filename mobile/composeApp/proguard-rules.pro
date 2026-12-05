# kotlinx.serialization and Ktor ship their own consumer rules; these cover the rest.

# Ktor references JVM classes that do not exist on Android.
-dontwarn java.lang.management.**
-dontwarn org.slf4j.**

# Keep line numbers for readable crash stack traces.
-keepattributes SourceFile,LineNumberTable
-renamesourcefileattribute SourceFile
