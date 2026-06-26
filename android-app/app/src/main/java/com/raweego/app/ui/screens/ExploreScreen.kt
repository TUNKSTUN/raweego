package com.raweego.app.ui.screens

import android.widget.Toast
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.pager.VerticalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Bookmark
import androidx.compose.material.icons.filled.BookmarkBorder
import androidx.compose.material.icons.filled.Favorite
import androidx.compose.material.icons.filled.FavoriteBorder
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.navigation.NavController
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import com.raweego.app.data.remote.PodcastExploreItem
import com.raweego.app.ui.screens.viewmodels.ExploreViewModel
import com.raweego.app.ui.viewmodels.EntitlementViewModel

@OptIn(ExperimentalFoundationApi::class)
@Composable
fun ExploreScreen(
    navController: NavController,
    viewModel: ExploreViewModel = hiltViewModel(),
    entitlementViewModel: EntitlementViewModel = hiltViewModel()
) {
    val podcasts by viewModel.podcasts.collectAsState()
    val isLoading by viewModel.isLoading.collectAsState()
    val entitlements by entitlementViewModel.entitlements.collectAsState()
    val context = LocalContext.current

    val pagerState = rememberPagerState(pageCount = { podcasts.size })
    var autoPlayEnabled by remember { mutableStateOf(true) }

    Box(modifier = Modifier.fillMaxSize().background(Color.Black)) {
        if (isLoading && podcasts.isEmpty()) {
            CircularProgressIndicator(modifier = Modifier.align(Alignment.Center), color = Color.White)
        } else if (podcasts.isEmpty()) {
            Text("No content to explore right now.", color = Color.White, modifier = Modifier.align(Alignment.Center))
        } else {
            VerticalPager(
                state = pagerState,
                modifier = Modifier.fillMaxSize()
            ) { page ->
                ReelPlayerItem(
                    item = podcasts[page],
                    isAutoPlay = autoPlayEnabled,
                    onLikeClick = { viewModel.toggleLike(podcasts[page].id) },
                    onBookmarkClick = { viewModel.toggleBookmark(podcasts[page].id) }
                )
            }
        }

        // Top Overlay (Back, Categories, Auto-play)
        TopOverlay(
            showCategories = !pagerState.isScrollInProgress && pagerState.currentPage == 0,
            autoPlayEnabled = autoPlayEnabled,
            onToggleAutoPlay = { autoPlayEnabled = !autoPlayEnabled },
            onBackClick = { navController.popBackStack() },
            onPostClick = {
                if (entitlements?.is_premium == true) {
                    Toast.makeText(context, "Select a podcast to post (Mock)", Toast.LENGTH_SHORT).show()
                } else {
                    navController.navigate("paywall")
                }
            }
        )
    }
}

@Composable
fun TopOverlay(
    showCategories: Boolean,
    autoPlayEnabled: Boolean,
    onToggleAutoPlay: () -> Unit,
    onBackClick: () -> Unit, 
    onPostClick: () -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(top = 48.dp) // Accounts for status bar
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            IconButton(onClick = onBackClick) {
                Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Back", tint = Color.White)
            }
            Text(
                text = "Explore",
                style = MaterialTheme.typography.titleLarge.copy(fontWeight = FontWeight.Bold),
                color = Color.White
            )
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = if (autoPlayEnabled) "Autoplay: ON" else "Autoplay: OFF",
                    color = Color.White.copy(alpha = 0.8f),
                    style = MaterialTheme.typography.labelSmall,
                    modifier = Modifier.clickable { onToggleAutoPlay() }.padding(end = 8.dp)
                )
                IconButton(onClick = onPostClick) {
                    Icon(Icons.Default.Add, contentDescription = "Post", tint = Color.White)
                }
            }
        }
        
        Spacer(modifier = Modifier.height(16.dp))
        
        AnimatedVisibility(
            visible = showCategories,
            enter = fadeIn(),
            exit = fadeOut()
        ) {
            val categories = listOf("Trending", "Self-Improvement", "Business", "Sci-Fi", "History")
            LazyRow(
                contentPadding = PaddingValues(horizontal = 24.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp)
            ) {
            items(categories.size) { index ->
                Surface(
                    color = if (index == 0) Color.White else Color.White.copy(alpha = 0.2f),
                    shape = RoundedCornerShape(16.dp),
                    modifier = Modifier.clickable { /* Filter */ }
                ) {
                    Text(
                        text = categories[index],
                        color = if (index == 0) Color.Black else Color.White,
                        style = MaterialTheme.typography.labelLarge,
                        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
                    )
                }
            }
        }
    }
    }
}

@Composable
fun ReelPlayerItem(
    item: PodcastExploreItem,
    isAutoPlay: Boolean,
    onLikeClick: () -> Unit,
    onBookmarkClick: () -> Unit
) {
    // A placeholder for the video/thumbnail
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(
                Brush.verticalGradient(
                    colors = listOf(Color(0xFF2C3E50), Color(0xFF000000))
                )
            )
    ) {
        // Center Play Icon (Mock Audio Visualizer)
        Icon(
            imageVector = Icons.Default.PlayArrow,
            contentDescription = "Play",
            tint = Color.White.copy(alpha = 0.5f),
            modifier = Modifier
                .size(100.dp)
                .align(Alignment.Center)
        )

        // Bottom Gradient to make text readable
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .fillMaxHeight(0.4f)
                .align(Alignment.BottomCenter)
                .background(
                    Brush.verticalGradient(
                        colors = listOf(Color.Transparent, Color.Black.copy(alpha = 0.8f))
                    )
                )
        )

        // Content Info
        Column(
            modifier = Modifier
                .align(Alignment.BottomStart)
                .padding(start = 24.dp, bottom = 48.dp, end = 80.dp) // Leave space for right icons
        ) {
            Text(
                text = item.author,
                style = MaterialTheme.typography.titleMedium.copy(fontWeight = FontWeight.Bold),
                color = Color.White
            )
            Spacer(modifier = Modifier.height(8.dp))
            Text(
                text = item.title,
                style = MaterialTheme.typography.bodyLarge,
                color = Color.White
            )
            Spacer(modifier = Modifier.height(8.dp))
            Text(
                text = "Audio Reel • ${item.created_at}",
                style = MaterialTheme.typography.labelSmall,
                color = Color.White.copy(alpha = 0.7f)
            )
        }

        // Right Actions (Like, Bookmark)
        Column(
            modifier = Modifier
                .align(Alignment.BottomEnd)
                .padding(end = 16.dp, bottom = 48.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(24.dp)
        ) {
            // Like
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                IconButton(onClick = onLikeClick) {
                    Icon(
                        imageVector = if (item.is_liked) Icons.Default.Favorite else Icons.Default.FavoriteBorder,
                        contentDescription = "Like",
                        tint = if (item.is_liked) Color.Red else Color.White,
                        modifier = Modifier.size(36.dp)
                    )
                }
                Text(text = item.likes_count.toString(), color = Color.White, style = MaterialTheme.typography.labelMedium)
            }

            // Bookmark
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                IconButton(onClick = onBookmarkClick) {
                    Icon(
                        imageVector = if (item.is_bookmarked) Icons.Default.Bookmark else Icons.Default.BookmarkBorder,
                        contentDescription = "Bookmark",
                        tint = if (item.is_bookmarked) MaterialTheme.colorScheme.primary else Color.White,
                        modifier = Modifier.size(36.dp)
                    )
                }
                Text(text = "Save", color = Color.White, style = MaterialTheme.typography.labelMedium)
            }
        }
    }
}

