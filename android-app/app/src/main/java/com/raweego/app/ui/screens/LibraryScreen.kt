package com.raweego.app.ui.screens

import android.widget.Toast
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.navigation.NavController
import com.raweego.app.data.remote.HistoryItem
import com.raweego.app.ui.screens.viewmodels.HomeViewModel
import com.raweego.app.ui.viewmodels.EntitlementViewModel
import com.raweego.app.ui.viewmodels.PodcastsViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LibraryScreen(
    navController: NavController,
    viewModel: HomeViewModel = hiltViewModel(),
    podcastsViewModel: PodcastsViewModel = hiltViewModel(),
    entitlementViewModel: EntitlementViewModel = hiltViewModel()
) {
    var selectedTabIndex by remember { mutableIntStateOf(0) }
    val tabs = listOf("Recents", "Downloads", "Playlists")
    
    val documents by viewModel.repository.documents.collectAsState()
    val isLoading by viewModel.repository.isLoading.collectAsState()
    val entitlements by entitlementViewModel.entitlements.collectAsState()
    val context = LocalContext.current
    var deleteDocument by remember { mutableStateOf<HistoryItem?>(null) }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("Your Library") },
                navigationIcon = {
                    IconButton(onClick = { navController.navigateUp() }) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back")
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(containerColor = MaterialTheme.colorScheme.background)
            )
        },
        containerColor = MaterialTheme.colorScheme.background
    ) { paddingValues ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(paddingValues)
        ) {
            TabRow(
                selectedTabIndex = selectedTabIndex,
                containerColor = MaterialTheme.colorScheme.background,
                contentColor = MaterialTheme.colorScheme.primary
            ) {
                tabs.forEachIndexed { index, title ->
                    Tab(
                        selected = selectedTabIndex == index,
                        onClick = { selectedTabIndex = index },
                        text = { Text(title) }
                    )
                }
            }

            LazyColumn(
                contentPadding = PaddingValues(24.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
                modifier = Modifier.fillMaxSize()
            ) {
                if (selectedTabIndex == 0) {
                    if (isLoading) {
                        item {
                            CircularProgressIndicator(modifier = Modifier.fillMaxWidth().wrapContentWidth(Alignment.CenterHorizontally))
                        }
                    } else if (documents.isEmpty()) {
                        item {
                            Text("No documents found in history.", style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    } else {
                        items(documents.size) { index ->
                            val doc = documents[index]
                            DocumentCard(
                                title = doc.title,
                                subtitle = "Status: ${doc.processing_state}",
                                onClick = { navController.navigate("player/${doc.id}") },
                                onGeneratePodcast = {
                                    if (entitlements?.is_premium != true && (entitlements?.limits?.documents ?: 0) >= 5) {
                                        navController.navigate("paywall")
                                    } else {
                                        podcastsViewModel.generatePodcast(doc.id, "Podcast: ${doc.title}")
                                        Toast.makeText(context, "Podcast generation started!", Toast.LENGTH_SHORT).show()
                                        navController.navigate("podcasts")
                                    }
                                },
                                onDelete = {
                                    deleteDocument = doc
                                }
                            )
                        }
                    }
                } else {
                    item {
                        Text("Nothing saved here yet.", style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }

    deleteDocument?.let { doc ->
        AlertDialog(
            onDismissRequest = { deleteDocument = null },
            title = { Text("Delete document") },
            text = { Text("Are you sure you want to delete '${doc.title}'? This cannot be undone.") },
            confirmButton = {
                TextButton(onClick = {
                    deleteDocument = null
                    viewModel.deleteDocument(doc.id, context)
                }) {
                    Text("Delete")
                }
            },
            dismissButton = {
                TextButton(onClick = { deleteDocument = null }) {
                    Text("Cancel")
                }
            }
        )
    }
}

