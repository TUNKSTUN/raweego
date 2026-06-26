package com.raweego.app.data.repository

import com.raweego.app.data.remote.HistoryItem
import com.raweego.app.data.remote.RaweegoApiService
import com.raweego.app.data.remote.SentenceRow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class DocumentRepository @Inject constructor(
    private val apiService: RaweegoApiService
) {
    private val _documents = MutableStateFlow<List<HistoryItem>>(emptyList())
    val documents: StateFlow<List<HistoryItem>> = _documents.asStateFlow()

    private val _isLoading = MutableStateFlow(false)
    val isLoading: StateFlow<Boolean> = _isLoading.asStateFlow()

    suspend fun fetchDocumentHistory() {
        _isLoading.value = true
        try {
            val history = apiService.getDocumentHistory()
            _documents.value = history
        } catch (e: Exception) {
            e.printStackTrace()
        } finally {
            _isLoading.value = false
        }
    }

    suspend fun deleteDocument(docId: String): Boolean {
        return apiService.deleteDocument(docId)
    }

    suspend fun getDocumentSentences(docId: String): List<SentenceRow> {
        return apiService.getDocumentSentences(docId)
    }
}
