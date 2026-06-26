package com.raweego.app.ui.screens.viewmodels

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.raweego.app.data.remote.RaweegoApiService
import com.raweego.app.data.remote.RaweegoWebSocketClient
import com.raweego.app.data.repository.DocumentRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class HomeViewModel @Inject constructor(
    val repository: DocumentRepository,
    private val apiService: RaweegoApiService,
    private val webSocketClient: RaweegoWebSocketClient
) : ViewModel() {

    enum class UploadState { IDLE, UPLOADING, PROCESSING }

    private val _uploadState = MutableStateFlow(UploadState.IDLE)
    val uploadState: StateFlow<UploadState> = _uploadState.asStateFlow()

    private val _trendingPodcasts = MutableStateFlow<List<com.raweego.app.data.remote.PodcastExploreItem>>(emptyList())
    val trendingPodcasts: StateFlow<List<com.raweego.app.data.remote.PodcastExploreItem>> = _trendingPodcasts.asStateFlow()

    init {
        // Fetch initial list
        viewModelScope.launch {
            repository.fetchDocumentHistory()
        }
        
        // Fetch trending podcasts
        viewModelScope.launch {
            try {
                _trendingPodcasts.value = apiService.getExplorePodcasts()
            } catch (e: Exception) {
                e.printStackTrace()
            }
        }

        // Listen for WebSocket events to dynamically update history
        viewModelScope.launch {
            webSocketClient.messages.collect { message ->
                // Basic JSON parsing or substring check (In production use kotlinx.serialization)
                if (message.contains("DOCUMENT_READY") || message.contains("processing_state")) {
                    if (message.contains("DOCUMENT_READY")) {
                        _uploadState.value = UploadState.IDLE
                    }
                    repository.fetchDocumentHistory() // Refresh the list
                }
            }
        }
    }
    
    fun refresh() {
        viewModelScope.launch {
            repository.fetchDocumentHistory()
        }
    }

    fun deleteDocument(docId: String, context: Context) {
        viewModelScope.launch {
            val deleted = repository.deleteDocument(docId)
            if (deleted) {
                repository.fetchDocumentHistory()
                kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                    android.widget.Toast.makeText(context, "Document deleted", android.widget.Toast.LENGTH_SHORT).show()
                }
            } else {
                kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                    android.widget.Toast.makeText(context, "Unable to delete document", android.widget.Toast.LENGTH_SHORT).show()
                }
            }
        }
    }

    fun uploadDocument(context: Context, uri: Uri) {
        val appContext = context.applicationContext
        viewModelScope.launch {
            _uploadState.value = UploadState.UPLOADING
            var result: Result<String> = Result.failure(Exception("Unknown error"))
            try {
                android.util.Log.d("UploadDebug", "Starting upload for uri $uri")
                var fileName = "document.pdf"
                val bytes: ByteArray? = if (uri == android.net.Uri.EMPTY) {
                    fileName = "fake_document.pdf"
                    "This is a fake PDF file for testing".toByteArray()
                } else {
                    appContext.contentResolver.query(uri, null, null, null, null)?.use { cursor ->
                        val nameIndex = cursor.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                        if (cursor.moveToFirst() && nameIndex >= 0) {
                            fileName = cursor.getString(nameIndex)
                            android.util.Log.d("UploadDebug", "Resolved filename to $fileName")
                        }
                    }

                    android.util.Log.d("UploadDebug", "Reading input stream on IO dispatcher")
                    kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
                        appContext.contentResolver.openInputStream(uri)?.use { it.readBytes() }
                    }
                }
                android.util.Log.d("UploadDebug", "Read ${bytes?.size ?: 0} bytes")

                if (bytes != null) {
                    android.util.Log.d("UploadDebug", "Calling API service")
                    result = apiService.uploadDocument(fileName, bytes)
                    android.util.Log.d("UploadDebug", "API call finished. isSuccess=${result.isSuccess}")
                    if (result.isSuccess) {
                        _uploadState.value = UploadState.PROCESSING
                        repository.fetchDocumentHistory()
                        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                            android.widget.Toast.makeText(appContext, "Upload successful! Processing document...", android.widget.Toast.LENGTH_LONG).show()
                        }
                    } else {
                        _uploadState.value = UploadState.IDLE
                        kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                            android.widget.Toast.makeText(appContext, "Upload failed. Please try again.", android.widget.Toast.LENGTH_LONG).show()
                        }
                    }
                } else {
                    android.util.Log.e("UploadDebug", "bytes were null!")
                    _uploadState.value = UploadState.IDLE
                    kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                        android.widget.Toast.makeText(appContext, "Could not read file.", android.widget.Toast.LENGTH_SHORT).show()
                    }
                }
            } catch (e: Exception) {
                android.util.Log.e("UploadDebug", "Caught exception: ${e.message}", e)
                _uploadState.value = UploadState.IDLE
                kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.Main) {
                    android.widget.Toast.makeText(appContext, "Error: ${e.message}", android.widget.Toast.LENGTH_SHORT).show()
                }
            }
        }
    }
}
