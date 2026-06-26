package com.raweego.app.data.local

import android.content.Context
import android.content.SharedPreferences
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class AppPreferences @Inject constructor(
    @ApplicationContext context: Context
) {
    private val prefs: SharedPreferences = context.getSharedPreferences("raweego_prefs", Context.MODE_PRIVATE)

    private val _isDarkMode = MutableStateFlow(prefs.getBoolean(KEY_DARK_MODE, false))
    val isDarkMode: StateFlow<Boolean> = _isDarkMode.asStateFlow()

    private val _notificationsEnabled = MutableStateFlow(prefs.getBoolean(KEY_NOTIFICATIONS, true))
    val notificationsEnabled: StateFlow<Boolean> = _notificationsEnabled.asStateFlow()

    private val _rememberMe = MutableStateFlow(prefs.getBoolean(KEY_REMEMBER_ME, false))
    val rememberMe: StateFlow<Boolean> = _rememberMe.asStateFlow()

    private val _savedEmail = MutableStateFlow(prefs.getString(KEY_SAVED_EMAIL, "") ?: "")
    val savedEmail: StateFlow<String> = _savedEmail.asStateFlow()

    fun setDarkMode(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_DARK_MODE, enabled).apply()
        _isDarkMode.value = enabled
    }

    fun setNotificationsEnabled(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_NOTIFICATIONS, enabled).apply()
        _notificationsEnabled.value = enabled
    }

    fun setRememberMe(enabled: Boolean) {
        prefs.edit().putBoolean(KEY_REMEMBER_ME, enabled).apply()
        _rememberMe.value = enabled
    }

    fun setSavedEmail(email: String) {
        prefs.edit().putString(KEY_SAVED_EMAIL, email).apply()
        _savedEmail.value = email
    }

    companion object {
        private const val KEY_DARK_MODE = "pref_dark_mode"
        private const val KEY_NOTIFICATIONS = "pref_notifications"
        private const val KEY_REMEMBER_ME = "pref_remember_me"
        private const val KEY_SAVED_EMAIL = "pref_saved_email"
    }
}
