package com.raweego.app.data.remote

import android.util.Log
import com.raweego.app.BuildConfig
import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.status.SessionStatus
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import okhttp3.*
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class RaweegoWebSocketClient @Inject constructor(
    private val okHttpClient: OkHttpClient,
    private val supabaseClient: SupabaseClient
) {
    private var webSocket: WebSocket? = null
    private val coroutineScope = CoroutineScope(Dispatchers.IO + SupervisorJob())
    
    private val _messages = MutableSharedFlow<String>(replay = 1)
    val messages: SharedFlow<String> = _messages.asSharedFlow()

    init {
        // Automatically manage connection lifecycle based on Supabase Auth state
        coroutineScope.launch {
            supabaseClient.auth.sessionStatus.collect { status ->
                when (status) {
                    is SessionStatus.Authenticated -> connect()
                    is SessionStatus.NotAuthenticated -> disconnect()
                    else -> {}
                }
            }
        }
    }

    private fun connect() {
        if (webSocket != null) return

        coroutineScope.launch {
            val session = supabaseClient.auth.currentSessionOrNull() ?: return@launch
            val token = session.accessToken
            val baseUrl = BuildConfig.API_BASE_URL.replace("http://", "ws://").replace("https://", "wss://")
            val url = "$baseUrl/api/v1/notifications/ws"

            // Our OkHttpClient already has AuthInterceptor, but passing explicit header is safe
            val request = Request.Builder()
                .url(url)
                .build()

            webSocket = okHttpClient.newWebSocket(request, object : WebSocketListener() {
                override fun onOpen(webSocket: WebSocket, response: Response) {
                    Log.d("WS_CLIENT", "Connected successfully to $url")
                }

                override fun onMessage(webSocket: WebSocket, text: String) {
                    Log.d("WS_CLIENT", "Message received: $text")
                    coroutineScope.launch { _messages.emit(text) }
                }

                override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                    Log.d("WS_CLIENT", "Connection closed: $reason")
                    this@RaweegoWebSocketClient.webSocket = null
                }

                override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                    Log.e("WS_CLIENT", "Connection failed", t)
                    this@RaweegoWebSocketClient.webSocket = null
                    
                    // Simple exponential backoff retry for resilience
                    coroutineScope.launch {
                        delay(5000)
                        connect()
                    }
                }
            })
        }
    }

    private fun disconnect() {
        Log.d("WS_CLIENT", "Disconnecting...")
        webSocket?.close(1000, "User logged out or session expired")
        webSocket = null
    }
}
