package com.raweego.app.di

import android.content.Context
import androidx.room.Room
import com.raweego.app.data.local.AppDao
import com.raweego.app.data.local.AppDatabase
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.android.qualifiers.ApplicationContext
import dagger.hilt.components.SingletonComponent
import javax.inject.Singleton

import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import net.sqlcipher.database.SupportFactory
import java.util.UUID

@Module
@InstallIn(SingletonComponent::class)
object DatabaseModule {

    @Provides
    @Singleton
    fun provideAppDatabase(@ApplicationContext context: Context): AppDatabase {
        val masterKey = MasterKey.Builder(context)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .build()
            
        val sharedPreferences = EncryptedSharedPreferences.create(
            context,
            "secure_db_prefs",
            masterKey,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM
        )
        
        var dbKey = sharedPreferences.getString("db_key", null)
        if (dbKey == null) {
            dbKey = UUID.randomUUID().toString()
            sharedPreferences.edit().putString("db_key", dbKey).apply()
        }
        
        val factory = SupportFactory(dbKey.toByteArray())

        return Room.databaseBuilder(
            context,
            AppDatabase::class.java,
            "raweego_db"
        ).openHelperFactory(factory)
         .build()
    }

    @Provides
    fun provideAppDao(database: AppDatabase): AppDao {
        return database.appDao()
    }
}
