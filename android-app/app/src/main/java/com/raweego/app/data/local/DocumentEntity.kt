package com.raweego.app.data.local

import androidx.room.Entity
import androidx.room.PrimaryKey

@Entity(tableName = "documents")
data class DocumentEntity(
    @PrimaryKey val id: String,
    val title: String,
    val fileUrl: String?,
    val isKeptOffline: Boolean = false,
    val totalChunks: Int = 0
)
