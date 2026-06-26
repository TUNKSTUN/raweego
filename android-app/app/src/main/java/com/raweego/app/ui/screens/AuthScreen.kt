package com.raweego.app.ui.screens

import android.widget.Toast
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import com.raweego.app.R
import com.raweego.app.data.SupabaseManager
import com.raweego.app.ui.screens.viewmodels.AuthViewModel
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.providers.builtin.Email
import io.github.jan.supabase.auth.providers.Google
import io.github.jan.supabase.auth.providers.Github
import kotlinx.coroutines.launch

@Composable
fun AuthScreen(viewModel: AuthViewModel = hiltViewModel()) {
    val context = LocalContext.current
    val coroutineScope = rememberCoroutineScope()

    val savedEmail by viewModel.savedEmail.collectAsState()
    val rememberMe by viewModel.rememberMe.collectAsState()

    var isLoginMode by remember { mutableStateOf(true) }
    var email by remember { mutableStateOf(if (rememberMe) savedEmail else "") }
    var password by remember { mutableStateOf("") }
    var isLoading by remember { mutableStateOf(false) }

    // Synchronize email field with savedEmail on load if rememberMe is true
    LaunchedEffect(savedEmail, rememberMe) {
        if (rememberMe && email.isBlank()) {
            email = savedEmail
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(32.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center
    ) {
        Image(
            painter = painterResource(id = R.drawable.logo_typography),
            contentDescription = "RaweeGo Logo",
            modifier = Modifier.height(64.dp),
            contentScale = ContentScale.Fit
        )

        Spacer(modifier = Modifier.height(32.dp))

        // Tab Row to switch between Login and Register
        TabRow(selectedTabIndex = if (isLoginMode) 0 else 1) {
            Tab(
                selected = isLoginMode,
                onClick = { isLoginMode = true },
                text = { Text("Login", fontWeight = if (isLoginMode) FontWeight.Bold else FontWeight.Normal) }
            )
            Tab(
                selected = !isLoginMode,
                onClick = { isLoginMode = false },
                text = { Text("Register", fontWeight = if (!isLoginMode) FontWeight.Bold else FontWeight.Normal) }
            )
        }

        Spacer(modifier = Modifier.height(24.dp))

        OutlinedTextField(
            value = email,
            onValueChange = { email = it },
            label = { Text("Email") },
            modifier = Modifier.fillMaxWidth(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
            singleLine = true
        )

        Spacer(modifier = Modifier.height(16.dp))

        OutlinedTextField(
            value = password,
            onValueChange = { password = it },
            label = { Text("Password") },
            visualTransformation = PasswordVisualTransformation(),
            modifier = Modifier.fillMaxWidth(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
            singleLine = true
        )

        if (isLoginMode) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Checkbox(
                    checked = rememberMe,
                    onCheckedChange = { viewModel.setRememberMe(it) }
                )
                Text(
                    text = "Remember Me",
                    style = MaterialTheme.typography.bodyMedium,
                    modifier = Modifier.padding(start = 4.dp)
                )
            }
        } else {
            Spacer(modifier = Modifier.height(32.dp))
        }

        Spacer(modifier = Modifier.height(16.dp))

        Button(
            onClick = {
                if (email.isBlank() || password.isBlank()) {
                    Toast.makeText(context, "Please enter email and password", Toast.LENGTH_SHORT).show()
                    return@Button
                }
                isLoading = true
                coroutineScope.launch {
                    try {
                        val loginEmail = if (!email.contains("@")) "$email@test.com" else email
                        val loginPassword = if (password.length < 6) password.padEnd(6, '1') else password

                        if (isLoginMode) {
                            SupabaseManager.client.auth.signInWith(Email) {
                                this.email = loginEmail
                                this.password = loginPassword
                            }
                            if (rememberMe) {
                                viewModel.saveEmail(email)
                            } else {
                                viewModel.clearSavedEmail()
                            }
                        } else {
                            SupabaseManager.client.auth.signUpWith(Email) {
                                this.email = loginEmail
                                this.password = loginPassword
                            }
                            if (SupabaseManager.client.auth.currentSessionOrNull() == null) {
                                Toast.makeText(context, "Account created! Please check your email to verify before logging in.", Toast.LENGTH_LONG).show()
                            } else {
                                Toast.makeText(context, "Account created & logged in", Toast.LENGTH_SHORT).show()
                            }
                        }
                    } catch (e: Exception) {
                        val action = if (isLoginMode) "Login" else "Registration"
                        Toast.makeText(context, "$action failed: ${e.message}", Toast.LENGTH_LONG).show()
                    } finally {
                        isLoading = false
                    }
                }
            },
            modifier = Modifier.fillMaxWidth().height(50.dp),
            enabled = !isLoading
        ) {
            if (isLoading) {
                CircularProgressIndicator(modifier = Modifier.size(24.dp), color = MaterialTheme.colorScheme.onPrimary)
            } else {
                Text(if (isLoginMode) "Login" else "Register")
            }
        }

        if (isLoginMode) {
            Spacer(modifier = Modifier.height(24.dp))
            
            Text(text = "OR", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            
            Spacer(modifier = Modifier.height(24.dp))

            OutlinedButton(
                onClick = {
                    coroutineScope.launch {
                        try {
                            SupabaseManager.client.auth.signInWith(Google) {
                                // Default scheme will be intercepted by AndroidManifest
                            }
                        } catch (e: Exception) {
                            Toast.makeText(context, "Google SSO failed: ${e.message}", Toast.LENGTH_LONG).show()
                        }
                    }
                },
                modifier = Modifier.fillMaxWidth().height(50.dp)
            ) {
                Text("Sign in with Google")
            }

            Spacer(modifier = Modifier.height(16.dp))

            OutlinedButton(
                onClick = {
                    coroutineScope.launch {
                        try {
                            SupabaseManager.client.auth.signInWith(Github) {
                                // Default scheme will be intercepted by AndroidManifest
                            }
                        } catch (e: Exception) {
                            Toast.makeText(context, "GitHub SSO failed: ${e.message}", Toast.LENGTH_LONG).show()
                        }
                    }
                },
                modifier = Modifier.fillMaxWidth().height(50.dp)
            ) {
                Text("Sign in with GitHub")
            }
        }
    }
}
