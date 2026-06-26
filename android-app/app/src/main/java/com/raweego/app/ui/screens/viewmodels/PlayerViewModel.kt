package com.raweego.app.ui.screens.viewmodels

import android.content.ComponentName
import android.content.Context
import android.os.Bundle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.Player
import androidx.media3.session.MediaController
import androidx.media3.session.SessionToken
import com.google.common.util.concurrent.ListenableFuture
import com.google.common.util.concurrent.MoreExecutors
import com.raweego.app.audio.LocalTtsManager
import com.raweego.app.data.local.AppDao
import com.raweego.app.services.RaweegoAudioService
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import com.raweego.app.BuildConfig
import com.raweego.app.data.remote.RaweegoApiService
import com.raweego.app.data.remote.VoiceProviderItem
import com.raweego.app.data.remote.VoiceItem
import com.raweego.app.data.remote.FlashcardItem
import com.raweego.app.data.repository.DocumentRepository
import kotlinx.coroutines.delay
import javax.inject.Inject

data class PlayerUiState(
    val title: String = "",
    val chunks: List<String> = emptyList(),
    val activeChunkIndex: Int = 0,
    val isPlaying: Boolean = false,
    val isControllerReady: Boolean = false,
    val isOfflineFallback: Boolean = false,
    val isGenerating: Boolean = false,
    val playbackSpeed: Float = 1.0f,
    val voiceProviders: List<VoiceProviderItem> = emptyList(),
    val activeProviderId: String = "",
    val voices: List<VoiceItem> = emptyList(),
    val activeVoiceId: String = "",
    val summaryText: String = "",
    val flashcards: List<FlashcardItem> = emptyList(),
    val isInsightsLoading: Boolean = false,
    val currentDocId: String? = null
)

@HiltViewModel
class PlayerViewModel @Inject constructor(
    @ApplicationContext private val context: Context,
    private val appDao: AppDao,
    private val localTtsManager: LocalTtsManager,
    private val apiService: RaweegoApiService,
    private val repository: DocumentRepository
) : ViewModel() {

    private val _state = MutableStateFlow(PlayerUiState())
    val state: StateFlow<PlayerUiState> = _state.asStateFlow()

    private var controllerFuture: ListenableFuture<MediaController>? = null
    private var mediaController: MediaController? = null
    private var pendingMediaItems: List<MediaItem>? = null
    private var pendingPrepareAfterSet = false

    init {
        initializeController()
        loadUserSettings()
        
        viewModelScope.launch {
            localTtsManager.completedUtterance.collect { utteranceId ->
                if (_state.value.isOfflineFallback && _state.value.isPlaying) {
                    val currentIndex = _state.value.activeChunkIndex
                    val nextIndex = currentIndex + 1
                    if (nextIndex < _state.value.chunks.size) {
                        _state.update { it.copy(activeChunkIndex = nextIndex) }
                        localTtsManager.speak(_state.value.chunks[nextIndex], "chunk_$nextIndex")
                    } else {
                        // End of document
                        _state.update { it.copy(isPlaying = false) }
                    }
                }
            }
        }
    }

    private fun loadUserSettings() {
        viewModelScope.launch {
            val settings = apiService.getUserSettings()
            settings?.playback?.speech_rate?.let { speed ->
                val safeSpeed = if (speed > 0f) speed else 1.0f
                _state.update { it.copy(playbackSpeed = safeSpeed) }
                mediaController?.setPlaybackSpeed(safeSpeed)
            }
        }
    }

    fun initializePlayer(context: Context) {
    }

    private fun initializeController() {
        val sessionToken = SessionToken(context, ComponentName(context, RaweegoAudioService::class.java))
        controllerFuture = MediaController.Builder(context, sessionToken).buildAsync()
        controllerFuture?.addListener({
            try {
                mediaController = controllerFuture?.get()
                _state.update { it.copy(isControllerReady = true) }
                restorePlaybackStateFromController()
                applyPendingMediaItems()

                mediaController?.addListener(object : Player.Listener {
                    override fun onIsPlayingChanged(isPlaying: Boolean) {
                        _state.update { it.copy(isPlaying = isPlaying) }
                    }

                    override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
                        val index = mediaController?.currentMediaItemIndex ?: 0
                        _state.update { it.copy(activeChunkIndex = index) }
                    }
                })
            } catch (e: Exception) {
                e.printStackTrace()
            }
        }, MoreExecutors.directExecutor())
    }

    private fun restorePlaybackStateFromController() {
        val controller = mediaController ?: return
        val currentItem = controller.currentMediaItem
        if (currentItem == null) return

        val metadata = currentItem.mediaMetadata
        val currentDocId = metadata.extras?.getString("documentId")
        val chunkText = metadata.extras?.getString("chunkText") ?: metadata.title?.toString().orEmpty()
        val title = metadata.title?.toString().takeUnless { it.isNullOrEmpty() } ?: _state.value.title.ifBlank { "Now Playing" }
        val index = controller.currentMediaItemIndex

        _state.update {
            it.copy(
                title = title,
                currentDocId = currentDocId ?: it.currentDocId,
                activeChunkIndex = index,
                isPlaying = controller.isPlaying,
                chunks = if (it.chunks.isNotEmpty()) it.chunks else listOf(chunkText)
            )
        }
    }

    fun loadDocument(docId: String) {
        viewModelScope.launch {
            try {
                var manifest = apiService.getAudioManifest(docId)
                if (manifest == null) {
                    _state.update { it.copy(isGenerating = true) }
                    apiService.generateAudio(docId)
                    
                    // Poll for up to 60 seconds (30 * 2s)
                    for (i in 0 until 30) {
                        delay(2000)
                        manifest = apiService.getAudioManifest(docId)
                        if (manifest != null && manifest.chunks.isNotEmpty()) {
                            break
                        }
                    }
                }
                
                _state.update { it.copy(isGenerating = false) }

                if (manifest != null && manifest.chunks.isNotEmpty()) {
                    val texts = manifest.chunks.map { it.text }
                    _state.update { it.copy(
                        title = "Document Player",
                        chunks = texts,
                        isOfflineFallback = false,
                        currentDocId = docId
                    ) }
                    
                    val items = manifest.chunks.mapIndexed { index, chunk ->
                        MediaItem.Builder()
                            .setMediaId(chunk.id)
                            .setUri("${BuildConfig.API_BASE_URL}/api/v1/narrations/stream/${chunk.id}")
                            .setMediaMetadata(
                                MediaMetadata.Builder()
                                    .setTitle("Chunk ${index + 1}")
                                    .setArtist("RaweeGo")
                                    .setExtras(Bundle().apply {
                                        putString("documentId", docId)
                                        putString("chunkId", chunk.id)
                                        putString("chunkText", chunk.text)
                                    })
                                    .build()
                            )
                            .build()
                    }

                    if (mediaController != null) {
                        mediaController?.setMediaItems(items)
                        mediaController?.prepare()
                    } else {
                        pendingMediaItems = items
                        pendingPrepareAfterSet = true
                    }
                } else {
                    enableOfflineFallback(docId)
                }
            } catch (e: Exception) {
                e.printStackTrace()
                _state.update { it.copy(isGenerating = false) }
                enableOfflineFallback(docId)
            }
        }
    }

    private suspend fun enableOfflineFallback(docId: String) {
        try {
            val sentences = repository.getDocumentSentences(docId)
            val texts = sentences.map { it.text }
            _state.update { it.copy(
                title = "Offline Mode",
                chunks = if (texts.isEmpty()) listOf("No text available for offline reading.") else texts,
                isOfflineFallback = true,
                currentDocId = docId
            ) }
        } catch (e: Exception) {
            _state.update { it.copy(
                title = "Offline Mode",
                chunks = listOf("Failed to load text."),
                isOfflineFallback = true,
                currentDocId = docId
            ) }
        }
    }

    private fun applyPendingMediaItems() {
        pendingMediaItems?.let { items ->
            mediaController?.setMediaItems(items)
            if (pendingPrepareAfterSet) {
                mediaController?.prepare()
            }
            pendingMediaItems = null
            pendingPrepareAfterSet = false
        }
    }

    fun togglePlayPause() {
        if (_state.value.isOfflineFallback) {
            val isPlaying = _state.value.isPlaying
            if (isPlaying) {
                localTtsManager.stop()
                _state.update { it.copy(isPlaying = false) }
            } else {
                val index = _state.value.activeChunkIndex
                val text = _state.value.chunks.getOrNull(index) ?: return
                localTtsManager.speak(text, "chunk_$index")
                _state.update { it.copy(isPlaying = true) }
            }
            return
        }
        val controller = mediaController ?: return
        if (controller.isPlaying) {
            controller.pause()
        } else {
            controller.play()
        }
    }

    fun skipToChunk(index: Int) {
        if (_state.value.isOfflineFallback) {
            if (index in _state.value.chunks.indices) {
                _state.update { it.copy(activeChunkIndex = index) }
                if (_state.value.isPlaying) {
                    localTtsManager.stop()
                    localTtsManager.speak(_state.value.chunks[index], "chunk_$index")
                }
            }
            return
        }
        mediaController?.seekToDefaultPosition(index)
    }

    fun skipForward() {
        skipBy(1)
    }

    fun skipBackward() {
        skipBy(-1)
    }

    fun skipBy(offset: Int) {
        if (_state.value.isOfflineFallback) {
            val target = (_state.value.activeChunkIndex + offset).coerceIn(0, (_state.value.chunks.size - 1).coerceAtLeast(0))
            skipToChunk(target)
            return
        }
        val currentIndex = mediaController?.currentMediaItemIndex ?: return
        val targetIndex = (currentIndex + offset).coerceIn(0, (mediaController?.mediaItemCount?.minus(1) ?: 0).coerceAtLeast(0))
        skipToChunk(targetIndex)
    }

    fun setPlaybackSpeed(speed: Float) {
        mediaController?.setPlaybackSpeed(speed)
        _state.update { it.copy(playbackSpeed = speed) }
        viewModelScope.launch {
            apiService.updatePlaybackSpeed(speed)
        }
    }

    fun loadVoices() {
        viewModelScope.launch {
            val providers = apiService.getVoiceProviders()
            if (providers.isNotEmpty()) {
                val firstProviderId = providers.first().id
                val fetchedVoices = apiService.getVoicesForProvider(firstProviderId)
                _state.update { 
                    it.copy(
                        voiceProviders = providers, 
                        activeProviderId = firstProviderId,
                        voices = fetchedVoices
                    ) 
                }
            }
        }
    }

    fun selectProvider(providerId: String) {
        viewModelScope.launch {
            val fetchedVoices = apiService.getVoicesForProvider(providerId)
            _state.update {
                it.copy(
                    activeProviderId = providerId,
                    voices = fetchedVoices
                )
            }
        }
    }

    fun setVoicePreference(docId: String, voiceId: String) {
        viewModelScope.launch {
            val success = apiService.setVoicePreference(docId, voiceId)
            if (success) {
                _state.update { it.copy(activeVoiceId = voiceId) }
                // Re-load document to apply new voice stream
                loadDocument(docId)
            }
        }
    }

    fun loadInsights(docId: String) {
        if (_state.value.summaryText.isNotEmpty() || _state.value.flashcards.isNotEmpty() || _state.value.isInsightsLoading) {
            return // Already loaded or loading
        }
        _state.update { it.copy(isInsightsLoading = true) }
        viewModelScope.launch {
            val summaryRes = apiService.generateSummary(docId)
            val studyRes = apiService.generateFlashcards(docId)
            _state.update { 
                it.copy(
                    isInsightsLoading = false,
                    summaryText = summaryRes?.summary ?: "Summary not available.",
                    flashcards = studyRes?.items ?: emptyList()
                )
            }
        }
    }

    override fun onCleared() {
        controllerFuture?.let { MediaController.releaseFuture(it) }
        super.onCleared()
    }
}
