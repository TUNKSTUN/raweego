package com.raweego.app.data

import io.github.jan.supabase.SupabaseClient
import io.github.jan.supabase.createSupabaseClient
import io.github.jan.supabase.auth.Auth
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.compose.auth.ComposeAuth
import io.github.jan.supabase.compose.auth.composeAuth
import io.github.jan.supabase.compose.auth.appleNativeLogin
import io.github.jan.supabase.compose.auth.googleNativeLogin

object SupabaseManager {
    // IMPORTANT: Replace these with your actual Supabase URL and Anon Key.
    // In production, these should be securely injected via BuildConfig or local.properties
    private const val SUPABASE_URL = "https://uhkcymzhgfuhlikcvcys.supabase.co"
    private const val SUPABASE_ANON_KEY = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6InVoa2N5bXpoZ2Z1aGxpa2N2Y3lzIiwicm9sZSI6ImFub24iLCJpYXQiOjE3ODE2NzQ5MzksImV4cCI6MjA5NzI1MDkzOX0.glfCICTsxB71LM9IMW7v8wTUXzzxSR_z4L-X5YttShU"

    val client: SupabaseClient by lazy {
        createSupabaseClient(
            supabaseUrl = SUPABASE_URL,
            supabaseKey = SUPABASE_ANON_KEY
        ) {
            install(Auth) {
                // Memory cache for session
            }
            install(ComposeAuth) {
                appleNativeLogin()
                googleNativeLogin(serverClientId = "") // Fallback to web OAuth if client ID is blank
            }
        }
    }
}
