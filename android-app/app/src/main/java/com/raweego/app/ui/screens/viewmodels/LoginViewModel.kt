package com.raweego.app.ui.screens.viewmodels

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import dagger.hilt.android.lifecycle.HiltViewModel
import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.providers.builtin.Email
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class LoginUiState(
    val emailInput: String = "admin@admin.com",
    val passwordInput: String = "admin",
    val isLoading: Boolean = false,
    val errorMessage: String? = null
)

@HiltViewModel
class LoginViewModel @Inject constructor(
    private val supabaseClient: SupabaseClient
) : ViewModel() {

    private val _state = MutableStateFlow(LoginUiState())
    val state: StateFlow<LoginUiState> = _state.asStateFlow()

    fun updateEmail(email: String) {
        _state.update { it.copy(emailInput = email) }
    }

    fun updatePassword(password: String) {
        _state.update { it.copy(passwordInput = password) }
    }

    fun login() {
        val currentState = _state.value
        if (currentState.emailInput.isBlank() || currentState.passwordInput.isBlank()) return

        _state.update { it.copy(isLoading = true, errorMessage = null) }

        viewModelScope.launch {
            try {
                supabaseClient.auth.signInWith(Email) {
                    email = currentState.emailInput
                    password = currentState.passwordInput
                }
                // Auth Guard will auto-redirect us to home
            } catch (e: Exception) {
                _state.update { it.copy(errorMessage = e.message ?: "Login failed", isLoading = false) }
            }
        }
    }
}
