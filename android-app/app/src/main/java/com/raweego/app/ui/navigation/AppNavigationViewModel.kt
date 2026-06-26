package com.raweego.app.ui.navigation

import androidx.lifecycle.ViewModel
import com.raweego.app.data.local.UserStore
import dagger.hilt.android.lifecycle.HiltViewModel
import javax.inject.Inject

@HiltViewModel
class AppNavigationViewModel @Inject constructor(
    val userStore: UserStore
) : ViewModel()
