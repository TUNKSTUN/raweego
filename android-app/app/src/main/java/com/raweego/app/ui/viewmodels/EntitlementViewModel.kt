package com.raweego.app.ui.viewmodels

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.raweego.app.data.remote.EntitlementsResponse
import com.raweego.app.data.remote.RaweegoApiService
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class EntitlementViewModel @Inject constructor(
    private val apiService: RaweegoApiService
) : ViewModel() {

    private val _entitlements = MutableStateFlow<EntitlementsResponse?>(null)
    val entitlements: StateFlow<EntitlementsResponse?> = _entitlements.asStateFlow()

    private val _isLoading = MutableStateFlow(false)
    val isLoading: StateFlow<Boolean> = _isLoading.asStateFlow()

    init {
        fetchEntitlements()
    }

    fun fetchEntitlements() {
        viewModelScope.launch {
            _isLoading.value = true
            val result = apiService.getEntitlements()
            if (result != null) {
                _entitlements.value = result
            }
            _isLoading.value = false
        }
    }

    fun purchasePlan(productId: String, receiptToken: String, onComplete: (Boolean) -> Unit) {
        viewModelScope.launch {
            _isLoading.value = true
            val success = apiService.purchasePlan(productId, receiptToken)
            if (success) {
                fetchEntitlements() // Refresh the entitlements
            }
            _isLoading.value = false
            onComplete(success)
        }
    }
}
