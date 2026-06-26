package com.raweego.app.ui.navigation

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.LibraryMusic
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Podcasts
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.MicExternalOn
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.WorkspacePremium
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.raweego.app.data.SupabaseManager
import com.raweego.app.ui.screens.*
import com.raweego.app.R
import io.github.jan.supabase.auth.auth
import androidx.hilt.navigation.compose.hiltViewModel
import kotlinx.coroutines.launch

@Composable
fun AppNavigation(
    viewModel: AppNavigationViewModel = hiltViewModel()
) {
    val sessionStatus by SupabaseManager.client.auth.sessionStatus.collectAsState()
    val userMetadata by viewModel.userStore.userMetadata.collectAsState()

    val drawerState = rememberDrawerState(initialValue = DrawerValue.Closed)
    val coroutineScope = rememberCoroutineScope()
    val mainNavController = rememberNavController()

    ModalNavigationDrawer(
        drawerState = drawerState,
        drawerContent = {
            ModalDrawerSheet(
                drawerContainerColor = MaterialTheme.colorScheme.surface,
                drawerTonalElevation = 2.dp,
                modifier = Modifier.width(300.dp)
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(bottom = 16.dp)
                ) {
                    // ── Logo ─────────────────────────────────────────────────
                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 24.dp, vertical = 28.dp)
                    ) {
                        Image(
                            painter = painterResource(id = R.drawable.logo_typography),
                            contentDescription = "RaweeGo Logo",
                            modifier = Modifier.height(48.dp),
                            contentScale = ContentScale.Fit
                        )
                    }

                    HorizontalDivider(
                        modifier = Modifier.padding(horizontal = 16.dp),
                        color = MaterialTheme.colorScheme.outlineVariant
                    )

                    // ── Profile card ─────────────────────────────────────────
                    Surface(
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("profile") { launchSingleTop = true }
                        },
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 16.dp, vertical = 12.dp),
                        color = MaterialTheme.colorScheme.surfaceVariant,
                        shape = MaterialTheme.shapes.medium,
                        tonalElevation = 1.dp
                    ) {
                        Row(
                            modifier = Modifier.padding(horizontal = 16.dp, vertical = 14.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            // Avatar placeholder — swap for AsyncImage/Coil when you have a real URL
                            Box(
                                modifier = Modifier
                                    .size(44.dp)
                                    .clip(CircleShape)
                                    .background(MaterialTheme.colorScheme.primary),
                                contentAlignment = Alignment.Center
                            ) {
                                Icon(
                                    imageVector = Icons.Default.Person,
                                    contentDescription = null,
                                    tint = MaterialTheme.colorScheme.onPrimary,
                                    modifier = Modifier.size(24.dp)
                                )
                            }

                            Spacer(Modifier.width(12.dp))

                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    text = userMetadata?.name ?: "Guest",
                                    style = MaterialTheme.typography.titleSmall,
                                    fontWeight = FontWeight.SemiBold,
                                    color = MaterialTheme.colorScheme.onSurface,
                                    maxLines = 1
                                )
                                Text(
                                    text = userMetadata?.email ?: "Not logged in",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    maxLines = 1
                                )
                            }
                        }
                    }

                    Spacer(Modifier.height(4.dp))

                    // ── Primary navigation ───────────────────────────────────
                    DrawerSectionLabel("Discover")

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.Home, contentDescription = null) },
                        label = { Text("Home") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("home") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.Search, contentDescription = null) },
                        label = { Text("Explore") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("explore") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.LibraryMusic, contentDescription = null) },
                        label = { Text("Library") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("library") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )


                    DrawerSectionLabel("Studio")

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.MicExternalOn, contentDescription = null) },
                        label = { Text("My Voices") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("my_voices") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.Podcasts, contentDescription = null) },
                        label = { Text("Podcasts") },
                        selected = false,
                        badge = { Icon(Icons.Default.WorkspacePremium, contentDescription = "Premium", tint = MaterialTheme.colorScheme.tertiary, modifier = Modifier.size(16.dp)) },
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("paywall") { launchSingleTop = true } // Navigates to Paywall because it's premium
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.WorkspacePremium, contentDescription = null) },
                        label = { Text("Premium") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("paywall") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    // ── Push settings + logout to the bottom ─────────────────
                    Spacer(Modifier.weight(1f))

                    HorizontalDivider(
                        modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp),
                        color = MaterialTheme.colorScheme.outlineVariant
                    )

                    NavigationDrawerItem(
                        icon = { Icon(Icons.Default.Settings, contentDescription = null) },
                        label = { Text("Settings") },
                        selected = false,
                        onClick = {
                            coroutineScope.launch { drawerState.close() }
                            mainNavController.navigate("settings") { launchSingleTop = true }
                        },
                        modifier = Modifier.padding(NavigationDrawerItemDefaults.ItemPadding)
                    )

                    Spacer(Modifier.height(12.dp))
                }
            }
        }
    ) {
        NavHost(navController = mainNavController, startDestination = "home") {
            composable("home") {
                HomeScreen(
                    navController = mainNavController,
                    onOpenDrawer = { coroutineScope.launch { drawerState.open() } }
                )
            }
            composable("explore") { ExploreScreen(navController = mainNavController) }
            composable("library") { LibraryScreen(navController = mainNavController) }
            composable("podcasts") { PodcastsScreen(navController = mainNavController) }
            composable("my_voices") { MyVoicesScreen(navController = mainNavController) }
            composable("paywall") { PaywallScreen(navController = mainNavController) }
            composable("settings") { SettingsScreen(navController = mainNavController) }
            composable("profile") { ProfileScreen(navController = mainNavController) }
            composable("player/{docId}") { backStackEntry ->
                val docId = backStackEntry.arguments?.getString("docId") ?: ""
                PlayerScreen(navController = mainNavController, docId = docId)
            }
        }
    }
}

// ── Small helper composable for section labels ────────────────────────────────
@Composable
private fun DrawerSectionLabel(title: String) {
    Text(
        text = title.uppercase(),
        style = MaterialTheme.typography.labelSmall,
        fontWeight = FontWeight.Bold,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(horizontal = 28.dp, vertical = 4.dp)
    )
}