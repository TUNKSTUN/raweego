package com.raweego.app.data.remote

import io.ktor.client.HttpClient
import io.ktor.client.call.body
import io.ktor.client.request.delete
import io.ktor.client.request.get
import io.ktor.client.request.post
import io.ktor.client.request.patch
import io.ktor.client.request.setBody
import io.ktor.client.request.forms.formData
import io.ktor.client.request.forms.submitFormWithBinaryData
import io.ktor.http.Headers
import io.ktor.http.HttpHeaders
import io.ktor.http.ContentType
import io.ktor.http.contentType
import io.ktor.client.statement.bodyAsText
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.Serializable
import javax.inject.Inject
import javax.inject.Singleton

@Serializable
data class ApiResponse<T>(
    val status: String? = null,
    val data: T? = null
)

@Serializable
data class ProgressInfo(
    val sentence_index: Int,
    val percentage: Double,
    val last_listened_at: String? = null
)

@Serializable
data class HistoryItem(
    val id: String,
    val title: String,
    val processing_state: String,
    val created_at: String,
    val author: String,
    val type: String,
    val total_pages: Int,
    val sentence_count: Int,
    val progress: ProgressInfo
)

@Serializable
data class HistoryResponse(
    val history: List<HistoryItem>
)

@Serializable
data class SentenceRow(
    val index: Int,
    val chapter_index: Int,
    val text: String
)

@Serializable
data class SentencesResponse(
    val document_id: String,
    val sentences: List<SentenceRow>
)

@Serializable
data class PodcastExploreItem(
    val id: String,
    val title: String,
    val author: String,
    val created_at: String,
    val likes_count: Int = 0,
    val is_liked: Boolean = false,
    val is_bookmarked: Boolean = false,
    val thumbnail_url: String? = null
)

@Serializable
data class PodcastExploreResponse(
    val podcasts: List<PodcastExploreItem>
)

@Serializable
data class ChunkMeta(
    val id: String,
    val start_index: Int,
    val end_index: Int,
    val audio_url: String = "",
    val duration: Double = 0.0,
    val status: String,
    val text: String
)

@Serializable
data class AudioManifestResponse(
    val narration_id: String,
    val document_id: String,
    val chunks: List<ChunkMeta>
)

@Serializable
data class GenerateAudioRequest(
    val document_id: String,
    val voice_pack_id: String? = null
)

@Serializable
data class PodcastRequest(
    val document_id: String,
    val title: String
)

@Serializable
data class PodcastResponse(
    val podcast_id: String,
    val status: String
)

@Serializable
data class PodcastItem(
    val id: String,
    val title: String,
    val status: String
)

@Serializable
data class PodcastDialogue(
    val id: String,
    val speaker_name: String,
    val text_content: String,
    val audio_url: String?,
    val line_index: Int
)

@Serializable
data class PodcastDetails(
    val id: String,
    val title: String,
    val status: String,
    val dialogues: List<PodcastDialogue>
)

@Serializable
data class VoiceProviderItem(
    val id: String,
    val name: String
)

@Serializable
data class VoiceProviderResponse(
    val data: List<VoiceProviderItem>
)

@Serializable
data class VoiceItem(
    val id: String,
    val name: String,
    val is_locked: Boolean = false
)

@Serializable
data class VoiceResponse(
    val data: List<VoiceItem>
)

@Serializable
data class VoicePreferenceRequest(
    val document_id: String,
    val voice_pack_id: String
)

@Serializable
data class PlaybackSettings(
    val speech_rate: Float? = null
)

@Serializable
data class UpdateSettingsRequest(
    val playback: PlaybackSettings
)

@Serializable
data class UserSettingsResponse(
    val playback: PlaybackSettings
)

@Serializable
data class SummaryRequest(
    val document_id: String,
    val type: String = "full"
)

@Serializable
data class SummaryResponse(
    val summary: String,
    val type: String? = null
)

@Serializable
data class StudyRequest(
    val document_id: String,
    val type: String = "flashcards"
)

@Serializable
data class FlashcardItem(
    val front: String = "",
    val back: String = "",
    val question: String = "",
    val answer: String = ""
)

@Serializable
data class StudyResponse(
    val type: String,
    val items: List<FlashcardItem> = emptyList()
)

@Singleton
class RaweegoApiService @Inject constructor(
    private val client: HttpClient
) {
    suspend fun getDocumentHistory(): List<HistoryItem> {
        return try {
            val response = client.get("/api/v1/documents/history")
            val body = response.body<ApiResponse<HistoryResponse>>()
            body.data?.history ?: emptyList()
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun deleteDocument(docId: String): Boolean {
        return try {
            val response = client.delete("/api/v1/documents/$docId")
            response.status.value in 200..299
        } catch (e: Exception) {
            e.printStackTrace()
            false
        }
    }

    suspend fun getDocumentSentences(docId: String): List<SentenceRow> {
        return try {
            val response = client.get("/api/v1/documents/$docId/sentences")
            val body = response.body<ApiResponse<SentencesResponse>>()
            body.data?.sentences ?: emptyList()
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun getExplorePodcasts(): List<PodcastExploreItem> {
        return try {
            val response = client.get("/api/v1/podcasts/explore")
            val body = response.body<ApiResponse<PodcastExploreResponse>>()
            body.data?.podcasts ?: emptyList()
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun getAudioManifest(docId: String): AudioManifestResponse? {
        return try {
            val response = client.get("/api/v1/narrations/continue/$docId")
            if (response.status.value == 404) return null
            response.body<ApiResponse<AudioManifestResponse>>().data
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun generateAudio(docId: String): Boolean {
        return try {
            val response = client.post("/api/v1/narrations") {
                contentType(ContentType.Application.Json)
                setBody(GenerateAudioRequest(document_id = docId))
            }
            response.status.value in 200..299
        } catch (e: Exception) {
            e.printStackTrace()
            false
        }
    }

    suspend fun uploadDocument(fileName: String, fileBytes: ByteArray): Result<String> {
        return try {
            val response = client.post("/api/v1/documents/upload") {
                setBody(
                    io.ktor.client.request.forms.MultiPartFormDataContent(
                        io.ktor.client.request.forms.formData {
                            append("file", fileBytes, io.ktor.http.Headers.build {
                                append(io.ktor.http.HttpHeaders.ContentDisposition, "filename=\"$fileName\"")
                            })
                        }
                    )
                )
            }
            val responseBody = response.bodyAsText()
            val json = Json { ignoreUnknownKeys = true }.parseToJsonElement(responseBody).jsonObject
            
            if (response.status.value in 200..299) {
                val dataObj = json["data"]?.jsonObject
                val message = dataObj?.get("message")?.jsonPrimitive?.content ?: "Upload successful"
                Result.success(message)
            } else {
                val message = json["message"]?.jsonPrimitive?.content ?: "Upload failed"
                Result.failure(Exception(message))
            }
        } catch (e: Exception) {
            e.printStackTrace()
            Result.failure(Exception(e.message ?: "Network error"))
        }
    }

    suspend fun getEntitlements(): EntitlementsResponse? {
        return try {
            val response = client.get("/api/v1/entitlements")
            if (response.status.value in 200..299) {
                response.body<ApiResponse<EntitlementsResponse>>().data
            } else {
                null
            }
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun purchasePlan(productId: String, receiptToken: String): Boolean {
        return try {
            val response = client.post("/api/v1/payments/purchase") {
                contentType(ContentType.Application.Json)
                setBody(PurchaseRequest("android", receiptToken, productId))
            }
            response.status.value in 200..299
        } catch (e: Exception) {
            e.printStackTrace()
            false
        }
    }

    suspend fun getPodcasts(): List<PodcastItem> {
        return try {
            val response = client.get("/api/v1/podcasts")
            if (response.status.value in 200..299) {
                response.body<ApiResponse<List<PodcastItem>>>().data ?: emptyList()
            } else {
                emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun getPodcastDetails(podcastId: String): PodcastDetails? {
        return try {
            val response = client.get("/api/v1/podcasts/$podcastId")
            if (response.status.value in 200..299) {
                response.body<ApiResponse<PodcastDetails>>().data
            } else {
                null
            }
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun generatePodcast(docId: String, title: String): String? {
        return try {
            val response = client.post("/api/v1/podcasts") {
                contentType(ContentType.Application.Json)
                setBody(PodcastRequest(document_id = docId, title = title))
            }
            if (response.status.value in 200..299) {
                val body = response.body<ApiResponse<PodcastResponse>>()
                body.data?.podcast_id
            } else {
                null
            }
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun getVoiceProviders(): List<VoiceProviderItem> {
        return try {
            val response = client.get("/api/v1/voice/providers")
            val body = response.body<ApiResponse<List<VoiceProviderItem>>>()
            body.data ?: emptyList()
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun getVoicesForProvider(providerId: String): List<VoiceItem> {
        return try {
            val response = client.get("/api/v1/voice/providers/$providerId/voices")
            if (response.status.value in 200..299) {
                val body = response.body<ApiResponse<List<VoiceItem>>>()
                body.data ?: emptyList()
            } else {
                emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
            emptyList()
        }
    }

    suspend fun setVoicePreference(docId: String, voicePackId: String): Boolean {
        return try {
            val response = client.post("/api/v1/voice/preferences") {
                contentType(ContentType.Application.Json)
                setBody(VoicePreferenceRequest(document_id = docId, voice_pack_id = voicePackId))
            }
            response.status.value in 200..299
        } catch (e: Exception) {
            e.printStackTrace()
            false
        }
    }

    suspend fun getUserSettings(): UserSettingsResponse? {
        return try {
            val response = client.get("/api/v1/users/settings")
            val body = response.body<ApiResponse<UserSettingsResponse>>()
            body.data
        } catch(e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun updatePlaybackSpeed(speed: Float): Boolean {
        return try {
            val response = client.patch("/api/v1/users/settings") {
                contentType(ContentType.Application.Json)
                setBody(UpdateSettingsRequest(playback = PlaybackSettings(speech_rate = speed)))
            }
            response.status.value in 200..299
        } catch(e: Exception) { 
            e.printStackTrace()
            false 
        }
    }

    suspend fun generateSummary(docId: String, type: String = "full"): SummaryResponse? {
        return try {
            val response = client.post("/api/v1/ai/summary") {
                contentType(ContentType.Application.Json)
                setBody(SummaryRequest(document_id = docId, type = type))
            }
            if (response.status.value in 200..299) {
                // The API actually returns `{ "data": { ... } }` wrapped via response.Success
                // Wait, let's look at ai_routes.go. Yes, it uses response.Success(c, result)
                // Let's create a generic DataWrapper or parse JsonObject.
                val jsonStr = response.bodyAsText()
                val json = Json { ignoreUnknownKeys = true }.parseToJsonElement(jsonStr).jsonObject
                val dataObj = json["data"]
                if (dataObj != null) {
                    Json { ignoreUnknownKeys = true }.decodeFromJsonElement(SummaryResponse.serializer(), dataObj)
                } else {
                    null
                }
            } else {
                null
            }
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }

    suspend fun generateFlashcards(docId: String, type: String = "flashcards"): StudyResponse? {
        return try {
            val response = client.post("/api/v1/ai/study") {
                contentType(ContentType.Application.Json)
                setBody(StudyRequest(document_id = docId, type = type))
            }
            if (response.status.value in 200..299) {
                val jsonStr = response.bodyAsText()
                val json = Json { ignoreUnknownKeys = true }.parseToJsonElement(jsonStr).jsonObject
                val dataObj = json["data"]
                if (dataObj != null) {
                    Json { ignoreUnknownKeys = true }.decodeFromJsonElement(StudyResponse.serializer(), dataObj)
                } else {
                    null
                }
            } else {
                null
            }
        } catch (e: Exception) {
            e.printStackTrace()
            null
        }
    }
}
