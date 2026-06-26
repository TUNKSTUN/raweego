package com.raweego.app.data.local

import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(tableName = "chunks")
data class ChunkEntity(
    @PrimaryKey val id: String,
    val documentId: String,
    val textContent: String,
    val chunkIndex: Int,
    val audioUrl: String?
)
