package com.raweego.app.data.local

import com.raweego.app.data.SupabaseManager
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.status.SessionStatus
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import javax.inject.Inject
import javax.inject.Singleton

data class UserMetadata(
    val name: String,
    val email: String,
    val avatarUrl: String? = null
)

@Singleton
class UserStore @Inject constructor() {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    
    private val _userMetadata = MutableStateFlow<UserMetadata?>(null)
    val userMetadata: StateFlow<UserMetadata?> = _userMetadata.asStateFlow()
    
    init {
        scope.launch {
            SupabaseManager.client.auth.sessionStatus.collect { status ->
                when (status) {
                    is SessionStatus.Authenticated -> {
                        val user = status.session.user
                        val metadata = user?.userMetadata?.jsonObject
                        val name = metadata?.get("name")?.jsonPrimitive?.content ?: "User"
                        val email = user?.email ?: "user@email.com"
                        val avatarUrl = metadata?.get("avatar_url")?.jsonPrimitive?.content
                        
                        _userMetadata.value = UserMetadata(name = name, email = email, avatarUrl = avatarUrl)
                    }
                    else -> {
                        _userMetadata.value = null
                    }
                }
            }
        }
    }
}
