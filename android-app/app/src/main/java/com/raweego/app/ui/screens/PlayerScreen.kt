package com.raweego.app.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.zIndex
import androidx.navigation.NavController
import kotlinx.coroutines.launch

import androidx.hilt.navigation.compose.hiltViewModel
import com.raweego.app.ui.screens.viewmodels.PlayerViewModel

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PlayerScreen(
    navController: NavController, 
    docId: String,
    viewModel: PlayerViewModel = hiltViewModel()
) {
    val state by viewModel.state.collectAsState()
    
    LaunchedEffect(docId) {
        viewModel.loadDocument(docId)
    }

    val listState = rememberLazyListState()
    val coroutineScope = rememberCoroutineScope()
    
    LaunchedEffect(state.activeChunkIndex, state.chunks.size) {
        if (state.chunks.isNotEmpty() && state.activeChunkIndex in state.chunks.indices) {
            listState.animateScrollToItem(state.activeChunkIndex)
        }
    }
    
    // Bottom Sheet State
    var showSettingsSheet by remember { mutableStateOf(false) }
    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    var selectedVoice by remember { mutableStateOf("Standard Voice") }
    var skipBufferLines by remember { mutableStateOf(1) }
    var podcastMode by remember { mutableStateOf(false) }

    // Right-Side TOC State
    var showTocDrawer by remember { mutableStateOf(false) }

    // Insights State
    var showInsightsSheet by remember { mutableStateOf(false) }
    
    LaunchedEffect(showInsightsSheet) {
        if (showInsightsSheet) {
            viewModel.loadInsights(docId)
        }
    }
    
    LaunchedEffect(showSettingsSheet) {
        if (showSettingsSheet && state.voiceProviders.isEmpty()) {
            viewModel.loadVoices()
        }
    }

    Box(modifier = Modifier.fillMaxSize()) {
        Scaffold(
            topBar = {
                TopAppBar(
                    title = { 
                        Column {
                            Text(state.title, style = MaterialTheme.typography.titleMedium.copy(fontWeight = FontWeight.Bold))
                            Text("${state.chunks.size} Sentences", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    },
                    navigationIcon = {
                        IconButton(onClick = { navController.navigateUp() }) {
                            Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Dashboard")
                        }
                    },
                    actions = {
                        IconButton(onClick = { showInsightsSheet = true }) {
                            Icon(androidx.compose.material.icons.Icons.Default.AutoAwesome, contentDescription = "Insights")
                        }
                        IconButton(onClick = { showTocDrawer = true }) {
                            Icon(Icons.Default.FormatListBulleted, contentDescription = "TOC")
                        }
                    },
                    colors = TopAppBarDefaults.topAppBarColors(
                        containerColor = MaterialTheme.colorScheme.background,
                        titleContentColor = MaterialTheme.colorScheme.onBackground,
                        navigationIconContentColor = MaterialTheme.colorScheme.onBackground,
                        actionIconContentColor = MaterialTheme.colorScheme.onBackground
                    )
                )
            },
            bottomBar = {
                PlayerFooter(
                    progress = (state.activeChunkIndex.toFloat() / (state.chunks.size - 1).coerceAtLeast(1)),
                    isPlaying = state.isPlaying,
                    onPlayPause = { viewModel.togglePlayPause() },
                    onSkipBack = { viewModel.skipBackward() },
                    onSkipForward = { viewModel.skipForward() },
                    onOpenSettings = { showSettingsSheet = true }
                )
            },
            containerColor = MaterialTheme.colorScheme.background
        ) { paddingValues ->
            if (state.isGenerating) {
                Box(
                    modifier = Modifier.fillMaxSize().padding(paddingValues),
                    contentAlignment = Alignment.Center
                ) {
                    Column(horizontalAlignment = Alignment.CenterHorizontally) {
                        CircularProgressIndicator(color = MaterialTheme.colorScheme.primary)
                        Spacer(modifier = Modifier.height(16.dp))
                        Text("Generating Audio Podcast...", color = MaterialTheme.colorScheme.onBackground, style = MaterialTheme.typography.titleMedium)
                    }
                }
            } else {
                LazyColumn(
                    state = listState,
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(paddingValues),
                    contentPadding = PaddingValues(horizontal = 24.dp, vertical = 200.dp), // Massive padding for teleprompter effect
                    verticalArrangement = Arrangement.spacedBy(24.dp)
                ) {
                    items(state.chunks.size) { index ->
                        val isActive = index == state.activeChunkIndex
                        val alpha by animateFloatAsState(targetValue = if (isActive) 1f else 0.3f, animationSpec = tween(300))
                        val scale by animateFloatAsState(targetValue = if (isActive) 1.02f else 1f, animationSpec = tween(300))

                        Text(
                            text = state.chunks[index],
                            style = MaterialTheme.typography.headlineMedium.copy(
                                fontWeight = if (isActive) FontWeight.Bold else FontWeight.Normal,
                                lineHeight = 40.sp
                            ),
                            color = MaterialTheme.colorScheme.onBackground,
                            modifier = Modifier
                                .alpha(alpha)
                                .scale(scale)
                                .clickable {
                                    viewModel.skipToChunk(index)
                                    coroutineScope.launch { listState.animateScrollToItem(index) }
                                }
                        )
                    }
                }
            }
        }

        // Right-Side Table of Contents Overlay
        AnimatedVisibility(
            visible = showTocDrawer,
            enter = slideInHorizontally(initialOffsetX = { it }), // Slide in from right
            exit = slideOutHorizontally(targetOffsetX = { it }),
            modifier = Modifier.align(Alignment.CenterEnd).zIndex(10f)
        ) {
            Surface(
                modifier = Modifier
                    .fillMaxHeight()
                    .width(300.dp),
                color = MaterialTheme.colorScheme.surfaceVariant,
                shadowElevation = 8.dp
            ) {
                Column(modifier = Modifier.fillMaxSize().statusBarsPadding().padding(16.dp)) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Text("Table of Contents", style = MaterialTheme.typography.titleMedium.copy(fontWeight = FontWeight.Bold))
                        IconButton(onClick = { showTocDrawer = false }) {
                            Icon(Icons.Default.Close, contentDescription = "Close TOC")
                        }
                    }
                    HorizontalDivider(modifier = Modifier.padding(vertical = 8.dp))
                    
                    val chunkSize = 20
                    val numParts = (state.chunks.size + chunkSize - 1) / chunkSize
                    
                    if (numParts <= 1) {
                        Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                            Text(
                                "Table of Contents is not available for short documents.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.padding(16.dp)
                            )
                        }
                    } else {
                        LazyColumn(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            items(numParts) { partIndex ->
                                val startIndex = partIndex * chunkSize
                                val isActive = state.activeChunkIndex in startIndex until (startIndex + chunkSize)
                                Surface(
                                    color = if (isActive) MaterialTheme.colorScheme.primaryContainer else Color.Transparent,
                                    shape = RoundedCornerShape(8.dp),
                                    modifier = Modifier.fillMaxWidth().clickable {
                                        viewModel.skipToChunk(startIndex)
                                        showTocDrawer = false
                                        coroutineScope.launch { listState.animateScrollToItem(startIndex) }
                                    }
                                ) {
                                    Column(modifier = Modifier.padding(12.dp)) {
                                        Text(
                                            text = "Part ${partIndex + 1}",
                                            color = if (isActive) MaterialTheme.colorScheme.onPrimaryContainer else MaterialTheme.colorScheme.onSurfaceVariant,
                                            style = MaterialTheme.typography.bodyLarge.copy(
                                                fontWeight = if (isActive) FontWeight.Bold else FontWeight.Normal
                                            )
                                        )
                                        Text(
                                            text = "Starts at line ${startIndex + 1}",
                                            color = if (isActive) MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.7f) else MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
                                            style = MaterialTheme.typography.labelSmall
                                        )
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    if (showSettingsSheet) {
        ModalBottomSheet(
            onDismissRequest = { showSettingsSheet = false },
            sheetState = sheetState,
            containerColor = MaterialTheme.colorScheme.surfaceVariant
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 24.dp, vertical = 16.dp)
            ) {
                Text("Player Settings", style = MaterialTheme.typography.titleLarge.copy(fontWeight = FontWeight.Bold))
                Spacer(modifier = Modifier.height(24.dp))
                
                // Voice Settings
                Text("Voice Selection", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                Spacer(modifier = Modifier.height(8.dp))
                
                // Provider Selection
                androidx.compose.foundation.lazy.LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    items(state.voiceProviders.size) { idx ->
                        val provider = state.voiceProviders[idx]
                        FilterChip(
                            selected = state.activeProviderId == provider.id,
                            onClick = { viewModel.selectProvider(provider.id) },
                            label = { Text(provider.name) }
                        )
                    }
                }
                Spacer(modifier = Modifier.height(8.dp))
                
                // Voice Selection
                androidx.compose.foundation.lazy.LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    items(state.voices.size) { idx ->
                        val voice = state.voices[idx]
                        FilterChip(
                            selected = state.activeVoiceId == voice.id,
                            onClick = {
                                if (voice.is_locked) {
                                    showSettingsSheet = false
                                    viewModel.togglePlayPause() // Auto-pause while navigating away
                                    navController.navigate("paywall")
                                } else {
                                    viewModel.setVoicePreference(docId, voice.id)
                                }
                            },
                            label = { Text(voice.name) },
                            leadingIcon = if (voice.is_locked) {
                                { Icon(Icons.Default.Lock, contentDescription = "Locked", modifier = Modifier.size(16.dp)) }
                            } else null
                        )
                    }
                }

                Spacer(modifier = Modifier.height(16.dp))

                // Premium Upsell
                if (state.voices.any { it.is_locked }) {
                    Button(
                        onClick = {
                            showSettingsSheet = false
                            viewModel.togglePlayPause() // Auto-pause while navigating away
                            navController.navigate("paywall")
                        },
                        modifier = Modifier.fillMaxWidth(),
                        colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.tertiary)
                    ) {
                        Icon(Icons.Default.WorkspacePremium, contentDescription = null, modifier = Modifier.padding(end = 8.dp))
                        Text("Unlock Premium Voices")
                    }
                    Spacer(modifier = Modifier.height(24.dp))
                }
                
                // Playback Settings
                Text("Playback Configuration", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                Spacer(modifier = Modifier.height(8.dp))
                
                Row(
                    verticalAlignment = Alignment.CenterVertically, 
                    modifier = Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(8.dp))
                        .clickable {
                            showSettingsSheet = false
                            viewModel.togglePlayPause()
                            navController.navigate("paywall")
                        }
                        .padding(vertical = 12.dp, horizontal = 8.dp)
                ) {
                    Text("Podcast Mode", modifier = Modifier.weight(1f), style = MaterialTheme.typography.bodyLarge.copy(fontWeight = FontWeight.Bold))
                    Icon(Icons.Default.WorkspacePremium, contentDescription = "Premium", tint = MaterialTheme.colorScheme.tertiary)
                }
                Text(
                    "Continuous flowing background audio without strict UI teleprompter locking.",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 8.dp)
                )

                Spacer(modifier = Modifier.height(24.dp))
                
                Text("Playback Speed", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                Spacer(modifier = Modifier.height(16.dp))
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceEvenly
                ) {
                    val speeds = listOf(0.75f, 1.0f, 1.25f, 1.5f, 2.0f)
                    speeds.forEach { speed ->
                        FilterChip(
                            selected = state.playbackSpeed == speed,
                            onClick = { viewModel.setPlaybackSpeed(speed) },
                            label = { Text("${speed}x") }
                        )
                    }
                }

                Spacer(modifier = Modifier.height(24.dp))
                
                Text("Navigation", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                Spacer(modifier = Modifier.height(16.dp))
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceEvenly
                ) {
                    OutlinedButton(onClick = { viewModel.skipBy(-50) }) { Text("-50 Lines") }
                    OutlinedButton(onClick = { viewModel.skipBy(-10) }) { Text("-10 Lines") }
                    OutlinedButton(onClick = { viewModel.skipBy(10) }) { Text("+10 Lines") }
                    OutlinedButton(onClick = { viewModel.skipBy(50) }) { Text("+50 Lines") }
                }

                Spacer(modifier = Modifier.height(32.dp))
            }
        }
    }

    if (showInsightsSheet) {
        ModalBottomSheet(
            onDismissRequest = { showInsightsSheet = false },
            sheetState = sheetState,
            containerColor = MaterialTheme.colorScheme.surfaceVariant
        ) {
            Column(modifier = Modifier.fillMaxWidth().fillMaxHeight(0.8f).padding(16.dp)) {
                Text("AI Insights", style = MaterialTheme.typography.titleLarge.copy(fontWeight = FontWeight.Bold))
                Spacer(modifier = Modifier.height(16.dp))
                if (state.isInsightsLoading) {
                    Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator()
                    }
                } else {
                    var selectedTab by remember { mutableStateOf(0) }
                    androidx.compose.material3.TabRow(selectedTabIndex = selectedTab) {
                        androidx.compose.material3.Tab(selected = selectedTab == 0, onClick = { selectedTab = 0 }, text = { Text("Summary") })
                        androidx.compose.material3.Tab(selected = selectedTab == 1, onClick = { selectedTab = 1 }, text = { Text("Flashcards") })
                    }
                    Spacer(modifier = Modifier.height(16.dp))
                    when (selectedTab) {
                        0 -> {
                            LazyColumn {
                                item {
                                    Text(state.summaryText, style = MaterialTheme.typography.bodyLarge)
                                }
                            }
                        }
                        1 -> {
                            LazyColumn(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                                items(state.flashcards.size) { idx ->
                                    val card = state.flashcards[idx]
                                    androidx.compose.material3.Card(modifier = Modifier.fillMaxWidth()) {
                                        Column(modifier = Modifier.padding(16.dp)) {
                                            Text("Q: ${card.front.ifEmpty { card.question }}", fontWeight = FontWeight.Bold)
                                            Spacer(modifier = Modifier.height(8.dp))
                                            Text("A: ${card.back.ifEmpty { card.answer }}")
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun PlayerFooter(
    progress: Float,
    isPlaying: Boolean,
    onPlayPause: () -> Unit,
    onSkipBack: () -> Unit,
    onSkipForward: () -> Unit,
    onOpenSettings: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(MaterialTheme.colorScheme.surfaceVariant)
            .padding(16.dp)
    ) {
        // Scrubber
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically
        ) {
            LinearProgressIndicator(
                progress = { progress },
                modifier = Modifier
                    .weight(1f)
                    .height(4.dp)
                    .clip(RoundedCornerShape(2.dp)),
                color = MaterialTheme.colorScheme.primary,
                trackColor = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.2f)
            )
        }
        
        Spacer(modifier = Modifier.height(16.dp))

        // Controls
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceEvenly,
            verticalAlignment = Alignment.CenterVertically
        ) {
            IconButton(onClick = { /* Volume */ }) {
                Icon(Icons.Default.VolumeUp, contentDescription = "Volume", tint = MaterialTheme.colorScheme.onSurface)
            }
            IconButton(onClick = onSkipBack, modifier = Modifier.size(48.dp)) {
                // We use standard skip icons since we are skipping lines now instead of seconds
                Icon(Icons.Default.SkipPrevious, contentDescription = "Previous Line", tint = MaterialTheme.colorScheme.onSurface, modifier = Modifier.size(32.dp))
            }
            
            Box(
                modifier = Modifier
                    .size(64.dp)
                    .clip(RoundedCornerShape(32.dp))
                    .background(MaterialTheme.colorScheme.primary)
                    .clickable { onPlayPause() },
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    if (isPlaying) Icons.Default.Pause else Icons.Default.PlayArrow,
                    contentDescription = "Play/Pause",
                    tint = Color.White,
                    modifier = Modifier.size(36.dp)
                )
            }

            IconButton(onClick = onSkipForward, modifier = Modifier.size(48.dp)) {
                Icon(Icons.Default.SkipNext, contentDescription = "Next Line", tint = MaterialTheme.colorScheme.onSurface, modifier = Modifier.size(32.dp))
            }
            IconButton(onClick = { onOpenSettings() }) {
                Icon(Icons.Default.Settings, contentDescription = "Settings", tint = MaterialTheme.colorScheme.onSurface)
            }
        }
    }
}
