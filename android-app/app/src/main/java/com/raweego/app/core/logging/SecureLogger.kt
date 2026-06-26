package com.raweego.app.core.logging

import com.raweego.app.BuildConfig
import timber.log.Timber

/**
 * Secure wrapper around Timber.
 * Ensures that sensitive information is never logged in production.
 */
object SecureLogger {
    fun init() {
        if (BuildConfig.DEBUG) {
            Timber.plant(Timber.DebugTree())
        } else {
            // In release builds, plant a custom tree that filters out debug/verbose logs
            // or drops all logs except for critical crash reporting.
            Timber.plant(CrashReportingTree())
        }
    }

    fun d(message: String, vararg args: Any) {
        Timber.d(message, *args)
    }

    fun i(message: String, vararg args: Any) {
        Timber.i(message, *args)
    }

    fun e(t: Throwable?, message: String, vararg args: Any) {
        Timber.e(t, message, *args)
    }

    fun w(message: String, vararg args: Any) {
        Timber.w(message, *args)
    }

    /**
     * A custom Timber Tree for Release builds.
     * Drops V, D, and I logs. Sends W and E logs to Crashlytics or a secure backend.
     */
    private class CrashReportingTree : Timber.Tree() {
        override fun log(priority: Int, tag: String?, message: String, t: Throwable?) {
            if (priority == android.util.Log.VERBOSE || priority == android.util.Log.DEBUG || priority == android.util.Log.INFO) {
                return
            }

            // TODO: Route error and warning logs to secure crash reporting (e.g. Firebase Crashlytics)
            // Example: FirebaseCrashlytics.getInstance().log(message)
            // if (t != null) FirebaseCrashlytics.getInstance().recordException(t)
        }
    }
}
