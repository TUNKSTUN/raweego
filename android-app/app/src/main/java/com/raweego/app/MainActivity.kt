package com.raweego.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.background
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.ui.Modifier
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import androidx.work.PeriodicWorkRequestBuilder
import androidx.work.WorkManager
import com.raweego.app.data.remote.RaweegoWebSocketClient
import com.raweego.app.ui.navigation.AppNavigation
import com.raweego.app.ui.screens.AuthScreen
import com.raweego.app.ui.theme.RaweegoTheme
import com.raweego.app.data.SupabaseManager
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.status.SessionStatus
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import com.raweego.app.workers.SyncWorker
import dagger.hilt.android.AndroidEntryPoint
import java.util.concurrent.TimeUnit
import javax.inject.Inject

@AndroidEntryPoint
class MainActivity : ComponentActivity() {

    @Inject
    lateinit var webSocketClient: RaweegoWebSocketClient

    override fun onCreate(savedInstanceState: Bundle?) {
        // 1. Install the modern Android 12+ Splash Screen API
        installSplashScreen()
        
        // 2. Enable Edge-to-Edge rendering for an immersive, premium UI
        enableEdgeToEdge()
        
        super.onCreate(savedInstanceState)

        // Bootstrap Background Synchronization
        val syncWorkRequest = PeriodicWorkRequestBuilder<SyncWorker>(15, TimeUnit.MINUTES).build()
        WorkManager.getInstance(this).enqueue(syncWorkRequest)
        
        // 3. Render the Jetpack Compose Application Graph
        setContent {
            RaweegoTheme {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background
                ) {
                    val sessionStatus by SupabaseManager.client.auth.sessionStatus.collectAsState()
                    when (sessionStatus) {
                        is SessionStatus.Authenticated -> AppNavigation()
                        is SessionStatus.NotAuthenticated -> AuthScreen()
                        else -> {
                            // Show loading instead of glitching to AuthScreen during Initialization
                            androidx.compose.foundation.layout.Box(
                                modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background),
                                contentAlignment = androidx.compose.ui.Alignment.Center
                            ) {
                                androidx.compose.material3.CircularProgressIndicator(color = MaterialTheme.colorScheme.primary)
                            }
                        }
                    }
                }
            }
        }
    }

    var filePickerCallback: ((android.net.Uri?) -> Unit)? = null

    val filePickerLauncher = registerForActivityResult(androidx.activity.result.contract.ActivityResultContracts.GetContent()) { uri ->
        filePickerCallback?.invoke(uri)
    }

    fun launchFilePicker(mimeType: String, onResult: (android.net.Uri?) -> Unit) {
        filePickerCallback = onResult
        filePickerLauncher.launch(mimeType)
    }
}
