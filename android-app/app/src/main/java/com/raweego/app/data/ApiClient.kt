package com.raweego.app.data

import com.connectrpc.ProtocolClientConfig
import com.connectrpc.extensions.GoogleJavaProtobufStrategy
import com.connectrpc.impl.ProtocolClient
import com.connectrpc.okhttp.ConnectOkHttpClient
import io.github.jan.supabase.auth.auth
import kotlinx.coroutines.runBlocking
import okhttp3.Interceptor
import okhttp3.OkHttpClient

/**
 * [ApiClient] is a singleton object that manages the ConnectRPC client configuration.
 * It provides a pre-configured [ProtocolClient] instance that handles authentication
 * by injecting Supabase access tokens into outgoing requests.
 */
object ApiClient {
    /**
     * The base URL of the Go ConnectRPC server.
     * Use "https://api.raweego.com" for production.
     * Use "http://10.0.2.2:8080" for Android Emulator.
     * Use "http://192.168.1.33:8080" for local network/physical device testing.
     */
    private const val BACKEND_URL = "http://192.168.1.33:8080"

    /**
     * An [Interceptor] that adds the Supabase JWT token to the "Authorization" header
     * for all outgoing network requests if a user session is active.
     */
    private val authInterceptor = Interceptor { chain ->
        val original = chain.request()
        val requestBuilder = original.newBuilder()
        
        // Inject Supabase Auth Token
        // Use .auth extension to access the Auth plugin in Supabase-kt
        val token = runBlocking {
            SupabaseManager.client.auth.currentSessionOrNull()?.accessToken
        }
        if (token != null) {
            requestBuilder.header("Authorization", "Bearer $token")
        }
        
        chain.proceed(requestBuilder.build())
    }

    /**
     * The [OkHttpClient] used by the [ProtocolClient], configured with [authInterceptor].
     */
    private val okHttpClient = OkHttpClient.Builder()
        .addInterceptor(authInterceptor)
        .build()

    /**
     * The [ProtocolClient] instance used to create service stubs and make RPC calls.
     * It is lazily initialized and uses [ConnectOkHttpClient] for the transport layer.
     */
    val client: ProtocolClient by lazy {
        ProtocolClient(
            httpClient = ConnectOkHttpClient(okHttpClient),
            config = ProtocolClientConfig(
                host = BACKEND_URL,
                serializationStrategy = GoogleJavaProtobufStrategy()
            )
        )
    }
}
