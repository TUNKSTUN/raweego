package com.raweego.app.ui.viewmodels

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.raweego.app.data.remote.PodcastItem
import com.raweego.app.data.remote.RaweegoApiService
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class PodcastsViewModel @Inject constructor(
    private val apiService: RaweegoApiService
) : ViewModel() {

    private val _podcasts = MutableStateFlow<List<PodcastItem>>(emptyList())
    val podcasts: StateFlow<List<PodcastItem>> = _podcasts.asStateFlow()

    private val _isLoading = MutableStateFlow(false)
    val isLoading: StateFlow<Boolean> = _isLoading.asStateFlow()

    init {
        fetchPodcasts()
    }

    fun fetchPodcasts() {
        viewModelScope.launch {
            _isLoading.value = true
            _podcasts.value = apiService.getPodcasts()
            _isLoading.value = false
        }
    }

    fun generatePodcast(docId: String, title: String) {
        viewModelScope.launch {
            _isLoading.value = true
            val podcastId = apiService.generatePodcast(docId, title)
            if (podcastId != null) {
                // Optimistically fetch the new list or wait
                fetchPodcasts()
                pollPodcastStatus(podcastId)
            } else {
                _isLoading.value = false
            }
        }
    }

    private fun pollPodcastStatus(podcastId: String) {
        viewModelScope.launch {
            var isReady = false
            var attempts = 0
            while (!isReady && attempts < 30) {
                delay(5000) // poll every 5 seconds
                val details = apiService.getPodcastDetails(podcastId)
                if (details?.status == "READY") {
                    isReady = true
                    fetchPodcasts()
                }
                attempts++
            }
        }
    }
}
