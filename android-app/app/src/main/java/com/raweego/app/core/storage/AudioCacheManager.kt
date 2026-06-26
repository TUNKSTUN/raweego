package com.raweego.app.core.storage

import android.content.Context
import dagger.hilt.android.qualifiers.ApplicationContext
import timber.log.Timber
import java.io.File
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class AudioCacheManager @Inject constructor(
    @ApplicationContext private val context: Context
) {

    private val cacheDirName = "secure_audio_cache"

    /**
     * Returns the dedicated directory for audio caching.
     * Uses Internal Storage (`Context.filesDir`) to prevent external access.
     */
    fun getSecureCacheDirectory(): File {
        val dir = File(context.filesDir, cacheDirName)
        if (!dir.exists()) {
            val created = dir.mkdirs()
            if (!created) {
                Timber.e("Failed to create secure audio cache directory.")
            }
        }
        return dir
    }

    /**
     * Saves an audio file to internal storage.
     * @param fileName Unique identifier/name for the file.
     * @param data The raw audio bytes.
     */
    fun saveAudioFile(fileName: String, data: ByteArray): File? {
        return try {
            val file = File(getSecureCacheDirectory(), fileName)
            file.writeBytes(data)
            file
        } catch (e: Exception) {
            Timber.e(e, "Failed to save audio file securely.")
            null
        }
    }

    /**
     * Retrieves an audio file if it exists.
     */
    fun getAudioFile(fileName: String): File? {
        val file = File(getSecureCacheDirectory(), fileName)
        return if (file.exists() && file.canRead()) file else null
    }

    /**
     * Deletes a specific audio file.
     */
    fun deleteAudioFile(fileName: String): Boolean {
        val file = File(getSecureCacheDirectory(), fileName)
        return if (file.exists()) {
            file.delete()
        } else {
            false
        }
    }

    /**
     * Cleans up all cached audio files older than the specified age in milliseconds.
     */
    fun cleanupExpiredCache(maxAgeMillis: Long) {
        val dir = getSecureCacheDirectory()
        val currentTime = System.currentTimeMillis()
        dir.listFiles()?.forEach { file ->
            val lastModified = file.lastModified()
            if (currentTime - lastModified > maxAgeMillis) {
                val deleted = file.delete()
                if (deleted) {
                    Timber.d("Deleted expired cache file: \${file.name}")
                }
            }
        }
    }

    /**
     * Wipes the entire secure audio cache.
     */
    fun clearAllCache() {
        val dir = getSecureCacheDirectory()
        dir.listFiles()?.forEach { file ->
            file.delete()
        }
        Timber.d("All secure audio caches cleared.")
    }
}
