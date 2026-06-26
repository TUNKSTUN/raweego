package com.raweego.app.ui.screens.viewmodels

import androidx.lifecycle.ViewModel
import com.raweego.app.data.local.AppPreferences
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.StateFlow
import javax.inject.Inject

@HiltViewModel
class AuthViewModel @Inject constructor(
    private val appPreferences: AppPreferences
) : ViewModel() {

    val rememberMe: StateFlow<Boolean> = appPreferences.rememberMe
    val savedEmail: StateFlow<String> = appPreferences.savedEmail

    fun setRememberMe(enabled: Boolean) {
        appPreferences.setRememberMe(enabled)
    }

    fun saveEmail(email: String) {
        appPreferences.setSavedEmail(email)
    }

    fun clearSavedEmail() {
        appPreferences.setSavedEmail("")
    }
}
