# R8/Proguard Rules for RaweeGo

# --- Hilt / Dagger ---
-keep,allowobfuscation,allowshrinking interface dagger.hilt.internal.GeneratedEntryPoint
-keep,allowobfuscation,allowshrinking interface dagger.hilt.internal.GeneratedComponentManager
-keepclassmembers class * {
    @javax.inject.Inject *;
    @dagger.Provides *;
    @dagger.Binds *;
    @dagger.hilt.InstallIn *;
}

# --- Room / SQLCipher ---
-keep class net.sqlcipher.** { *; }
-keep class net.sqlcipher.database.** { *; }
-keep class org.sqlite.database.** { *; }
-keep class * extends androidx.room.RoomDatabase
-keepclassmembers class * extends androidx.room.RoomDatabase {
    <init>(...);
}
-keep class * implements androidx.room.RoomDatabase

# --- Retrofit / OkHttp ---
-keepattributes Signature
-keepattributes Exceptions
-keepclasseswithmembers class * {
    @retrofit2.http.* <methods>;
}
-keepclassmembers interface * {
    @retrofit2.http.* <methods>;
}
-dontwarn okhttp3.**
-dontwarn okio.**
-dontwarn javax.annotation.**
-keepnames class okhttp3.internal.publicsuffix.PublicSuffixDatabase

# --- Kotlin Serialization ---
-keepattributes *Annotation*, InnerClasses
-dontnote kotlinx.serialization.AnnotationsKd
-keep,allowshrinking class * {
    @kotlinx.serialization.Serializable <fields>;
}

# --- Media3 / ExoPlayer ---
-keep class androidx.media3.** { *; }
-dontwarn androidx.media3.**

# --- ConnectRPC ---
-keep class com.connectrpc.** { *; }
-keep class com.google.protobuf.** { *; }

# --- Security / Encryption ---
-keep class androidx.security.crypto.** { *; }
-keep class com.scottyab.rootbeer.** { *; }
-keep class com.aheaditec.talsec_security.** { *; }

# --- Domain / App Logic Obfuscation ---
# We aggressively obfuscate our own app logic, but keep data classes used in Serialization.
-repackageclasses ''
-flattenpackagehierarchy ''
-keepattributes SourceFile,LineNumberTable
-renamesourcefileattribute SourceFile

# Disable Timber logging via R8 in Release (if not already handled by tree logic)
-assumenosideeffects class timber.log.Timber {
    public static *** d(...);
    public static *** v(...);
    public static *** i(...);
}
