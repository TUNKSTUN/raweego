package com.raweego.app.di

import com.connectrpc.ProtocolClientConfig
import com.connectrpc.extensions.GoogleJavaProtobufStrategy
import com.connectrpc.impl.ProtocolClient
import com.connectrpc.okhttp.ConnectOkHttpClient
import com.raweego.app.BuildConfig
import com.raweego.app.data.SupabaseManager
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.auth.auth
import io.ktor.client.HttpClient
import io.ktor.client.engine.okhttp.OkHttp
import io.ktor.client.plugins.contentnegotiation.ContentNegotiation
import io.ktor.client.plugins.defaultRequest
import io.ktor.serialization.kotlinx.json.json
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import okhttp3.Interceptor
import okhttp3.OkHttpClient
import okhttp3.CertificatePinner
import java.util.concurrent.TimeUnit
import javax.inject.Singleton

@Module
@InstallIn(SingletonComponent::class)
object NetworkModule {

    @Provides
    @Singleton
    fun provideSupabaseClient(): SupabaseClient {
        return SupabaseManager.client
    }

    private fun authInterceptor(supabaseClient: SupabaseClient): Interceptor {
        return Interceptor { chain ->
            val original = chain.request()
            val requestBuilder = original.newBuilder()
            
            // Inject Supabase Auth Token
            val token = runBlocking {
                supabaseClient.auth.currentSessionOrNull()?.accessToken
            }
            
            if (token != null) {
                requestBuilder.header("Authorization", "Bearer $token")
            }
            
            chain.proceed(requestBuilder.build())
        }
    }

    private fun signatureInterceptor(): Interceptor {
        return Interceptor { chain ->
            val original = chain.request()
            // Placeholder for HMAC request signing logic.
            // Example: val signature = HMAC(original.url.toString(), secret)
            val signedRequest = original.newBuilder()
                .header("X-App-Signature", "generated-signature-hash")
                .build()
            chain.proceed(signedRequest)
        }
    }

    @Provides
    @Singleton
    fun provideOkHttpClient(supabaseClient: SupabaseClient): OkHttpClient {
        val certificatePinner = CertificatePinner.Builder()
            .add("api.raweego.com", "sha256/r/mIkG3eEpVdm+u/ko/cwxzOMo1bk4TyHIlByibiA5E=")
            .add("api.raweego.com", "sha256/WoiWRyIOVNa9ihaBciRSC7XHjliYS9VwUGOIud4PB18=")
            .build()

        return OkHttpClient.Builder()
            .certificatePinner(certificatePinner)
            .addInterceptor(authInterceptor(supabaseClient))
            .addInterceptor(signatureInterceptor())
            .connectTimeout(30, TimeUnit.SECONDS)
            .readTimeout(30, TimeUnit.SECONDS)
            .writeTimeout(30, TimeUnit.SECONDS)
            .retryOnConnectionFailure(true)
            .build()
    }

    @Provides
    @Singleton
    fun provideKtorHttpClient(okHttpClient: OkHttpClient): HttpClient {
        return HttpClient(OkHttp) {
            engine {
                preconfigured = okHttpClient
            }
            install(ContentNegotiation) {
                json(Json {
                    prettyPrint = true
                    isLenient = true
                    ignoreUnknownKeys = true
                })
            }
            defaultRequest {
                url(BuildConfig.API_BASE_URL)
            }
        }
    }

    @Provides
    @Singleton
    fun provideProtocolClient(okHttpClient: OkHttpClient): ProtocolClient {
        return ProtocolClient(
            httpClient = ConnectOkHttpClient(okHttpClient),
            config = ProtocolClientConfig(
                host = BuildConfig.API_BASE_URL,
                serializationStrategy = GoogleJavaProtobufStrategy()
            )
        )
    }
}
