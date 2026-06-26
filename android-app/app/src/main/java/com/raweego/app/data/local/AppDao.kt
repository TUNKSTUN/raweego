package com.raweego.app.data.local

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import kotlinx.coroutines.flow.Flow

@Dao
interface AppDao {
    @Query("SELECT * FROM documents WHERE id = :docId")
    fun getDocument(docId: String): Flow<DocumentEntity?>

    @Query("SELECT * FROM documents")
    fun getAllDocuments(): Flow<List<DocumentEntity>>

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertDocument(document: DocumentEntity)

    @Query("SELECT * FROM chunks WHERE documentId = :docId ORDER BY chunkIndex ASC")
    fun getChunksForDocument(docId: String): Flow<List<ChunkEntity>>

    @Insert(onConflict = OnConflictStrategy.REPLACE)
    suspend fun insertChunks(chunks: List<ChunkEntity>)

    @Query("UPDATE documents SET isKeptOffline = :isKept WHERE id = :docId")
    suspend fun updateOfflineStatus(docId: String, isKept: Boolean)
}
