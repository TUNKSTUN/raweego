package com.raweego.app.core.security

import android.content.Context
import android.net.Uri
import android.webkit.MimeTypeMap
import timber.log.Timber
import java.io.InputStream

object DocumentValidator {

    private const val MAX_FILE_SIZE_BYTES = 50 * 1024 * 1024L // 50 MB
    
    // Allowed MIME types
    private val ALLOWED_MIME_TYPES = setOf(
        "application/pdf",
        "application/epub+zip",
        "application/vnd.openxmlformats-officedocument.wordprocessingml.document" // DOCX
    )

    // Known malicious magic bytes to explicitly block
    // "PK\u0003\u0004" is ZIP, which APK and DOCX also use. We must be careful.
    // Instead of blocking ZIP entirely, we block MZ (EXE), DEX (APK specific DEX), ISO, etc.
    private val BLOCKED_MAGIC_BYTES = listOf(
        byteArrayOf(0x4D, 0x5A), // MZ (Windows EXE)
        byteArrayOf(0x64, 0x65, 0x78, 0x0A), // DEX file (Android)
        byteArrayOf(0x7F, 0x45, 0x4C, 0x46)  // ELF (Linux/Android binary)
    )

    fun validate(context: Context, uri: Uri): Result<Unit> {
        return try {
            // 1. Validate File Size
            val cursor = context.contentResolver.query(uri, null, null, null, null)
            cursor?.use {
                if (it.moveToFirst()) {
                    val sizeIndex = it.getColumnIndex(android.provider.OpenableColumns.SIZE)
                    if (sizeIndex != -1) {
                        val size = it.getLong(sizeIndex)
                        if (size > MAX_FILE_SIZE_BYTES) {
                            return Result.failure(SecurityException("File exceeds maximum allowed size."))
                        }
                    }
                }
            }

            // 2. Validate MIME Type
            val mimeType = context.contentResolver.getType(uri)
            if (mimeType == null || !ALLOWED_MIME_TYPES.contains(mimeType)) {
                Timber.w("Rejected file with invalid MIME type: $mimeType")
                return Result.failure(SecurityException("Invalid file type. Only PDF, EPUB, and DOCX are allowed."))
            }

            // 3. Validate Magic Bytes
            val inputStream = context.contentResolver.openInputStream(uri)
            if (inputStream != null) {
                if (containsBlockedMagicBytes(inputStream)) {
                    return Result.failure(SecurityException("Malicious file signature detected."))
                }
            } else {
                return Result.failure(Exception("Could not open file."))
            }

            Result.success(Unit)
        } catch (e: Exception) {
            Timber.e(e, "Error validating document")
            Result.failure(e)
        }
    }

    private fun containsBlockedMagicBytes(inputStream: InputStream): Boolean {
        return try {
            val header = ByteArray(4)
            val bytesRead = inputStream.read(header, 0, 4)
            if (bytesRead < 2) return false

            for (blocked in BLOCKED_MAGIC_BYTES) {
                var matches = true
                for (i in blocked.indices) {
                    if (i < bytesRead && header[i] != blocked[i]) {
                        matches = false
                        break
                    }
                }
                if (matches) return true
            }
            false
        } finally {
            inputStream.close()
        }
    }
}
