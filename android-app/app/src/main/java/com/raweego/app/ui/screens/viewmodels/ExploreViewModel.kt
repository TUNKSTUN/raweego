package com.raweego.app.ui.screens.viewmodels

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.raweego.app.data.remote.PodcastExploreItem
import com.raweego.app.data.remote.RaweegoApiService
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class ExploreViewModel @Inject constructor(
    private val apiService: RaweegoApiService
) : ViewModel() {

    private val _podcasts = MutableStateFlow<List<PodcastExploreItem>>(emptyList())
    val podcasts: StateFlow<List<PodcastExploreItem>> = _podcasts.asStateFlow()

    private val _isLoading = MutableStateFlow(false)
    val isLoading: StateFlow<Boolean> = _isLoading.asStateFlow()

    init {
        fetchTrendingPodcasts()
    }

    fun fetchTrendingPodcasts() {
        _isLoading.value = true
        viewModelScope.launch {
            try {
                val results = apiService.getExplorePodcasts()
                if (results.isEmpty()) {
                    _podcasts.value = getMockData()
                } else {
                    _podcasts.value = results
                }
            } catch (e: Exception) {
                e.printStackTrace()
                _podcasts.value = getMockData() // Fallback to rich mock data for UI testing
            } finally {
                _isLoading.value = false
            }
        }
    }

    fun toggleLike(id: String) {
        _podcasts.update { currentList ->
            currentList.map {
                if (it.id == id) {
                    it.copy(
                        is_liked = !it.is_liked,
                        likes_count = if (it.is_liked) it.likes_count - 1 else it.likes_count + 1
                    )
                } else it
            }
        }
    }

    fun toggleBookmark(id: String) {
        _podcasts.update { currentList ->
            currentList.map {
                if (it.id == id) {
                    it.copy(is_bookmarked = !it.is_bookmarked)
                } else it
            }
        }
    }

    private fun getMockData(): List<PodcastExploreItem> {
        return listOf(
            PodcastExploreItem("1", "The Future of AI Agents", "Tech Daily", "2023-10-25", 1450, false, false, null),
            PodcastExploreItem("2", "Stoicism for Modern Life", "Daily Mind", "2023-10-24", 8900, true, false, null),
            PodcastExploreItem("3", "Deep Dive: Rust vs Go", "Code Cast", "2023-10-23", 230, false, true, null),
            PodcastExploreItem("4", "History of the Roman Empire", "History Buff", "2023-10-20", 45000, false, false, null)
        )
    }
}
