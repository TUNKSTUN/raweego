package com.raweego.app.core.integrity

import android.content.Context
import com.google.android.play.core.integrity.IntegrityManagerFactory
import com.google.android.play.core.integrity.IntegrityTokenRequest
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.tasks.await
import timber.log.Timber
import java.util.UUID
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class PlayIntegrityManager @Inject constructor(
    @ApplicationContext private val context: Context
) {

    /**
     * Requests a Play Integrity Token from Google Play Services.
     * The `nonce` should ideally be fetched from your secure backend to prevent replay attacks.
     * 
     * @param nonce A unique cryptographic nonce provided by the backend.
     * @return The integrity token as a base64 encoded string, or null if it fails.
     */
    suspend fun fetchIntegrityToken(nonce: String): String? {
        return try {
            val integrityManager = IntegrityManagerFactory.create(context)
            
            // Build the request
            val request = IntegrityTokenRequest.builder()
                .setCloudProjectNumber(getCloudProjectNumber()) // Replace with your actual GCP number
                .setNonce(nonce)
                .build()

            // Fetch the token (this requires network and Play Services)
            val response = integrityManager.requestIntegrityToken(request).await()
            val token = response.token()
            
            Timber.d("Play Integrity token fetched successfully.")
            token
        } catch (e: Exception) {
            Timber.e(e, "Failed to fetch Play Integrity token.")
            null
        }
    }

    /**
     * Utility for frontend testing when backend isn't ready. 
     * DO NOT USE IN PRODUCTION. Always get nonce from backend.
     */
    fun generateClientSideNonce(): String {
        return UUID.randomUUID().toString()
    }

    private fun getCloudProjectNumber(): Long {
        // TODO: Replace with your actual Google Cloud Project Number linked to Play Console
        return 123456789012L
    }
}
