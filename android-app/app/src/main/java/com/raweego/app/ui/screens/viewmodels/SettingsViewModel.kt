package com.raweego.app.ui.screens.viewmodels

import androidx.lifecycle.ViewModel
import com.raweego.app.data.local.AppPreferences
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.StateFlow
import javax.inject.Inject

@HiltViewModel
class SettingsViewModel @Inject constructor(
    private val appPreferences: AppPreferences
) : ViewModel() {

    val isDarkMode: StateFlow<Boolean> = appPreferences.isDarkMode
    val notificationsEnabled: StateFlow<Boolean> = appPreferences.notificationsEnabled

    fun toggleDarkMode(enabled: Boolean) {
        appPreferences.setDarkMode(enabled)
    }

    fun toggleNotifications(enabled: Boolean) {
        appPreferences.setNotificationsEnabled(enabled)
    }
}
