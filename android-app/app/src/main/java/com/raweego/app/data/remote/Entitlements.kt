package com.raweego.app.data.remote

import kotlinx.serialization.Serializable

@Serializable
data class EntitlementsResponse(
    val plan: String,
    val is_premium: Boolean,
    val features: EntitlementFeatures,
    val limits: EntitlementLimits
)

@Serializable
data class EntitlementFeatures(
    val premium_voices: Boolean,
    val unlimited_uploads: Boolean,
    val offline_download: Boolean,
    val ai_study: Boolean,
    val ai_ask: Boolean,
    val ai_summary: Boolean
)

@Serializable
data class EntitlementLimits(
    val documents: Int,
    val narration_minutes: Int,
    val ai_requests: Int,
    val storage_bytes: Long
)

@Serializable
data class PurchaseRequest(
    val platform: String,
    val receipt_token: String,
    val product_id: String
)
