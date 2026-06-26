package com.raweego.app.core.integrity

import android.content.Context
import com.scottyab.rootbeer.RootBeer
import dagger.hilt.android.qualifiers.ApplicationContext
import timber.log.Timber
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class RootDetector @Inject constructor(
    @ApplicationContext private val context: Context
) {

    /**
     * Checks if the device is rooted or has dangerous su binaries.
     * Combines multiple RootBeer heuristics.
     */
    fun isDeviceRooted(): Boolean {
        val rootBeer = RootBeer(context)
        
        val isRooted = rootBeer.isRooted
        val hasRootManagementApps = rootBeer.detectRootManagementApps()
        val hasPotentiallyDangerousApps = rootBeer.detectPotentiallyDangerousApps()
        val hasSuBinary = rootBeer.checkForSuBinary()
        val hasBusyBox = rootBeer.checkForBusyBoxBinary()
        
        if (isRooted || hasRootManagementApps || hasPotentiallyDangerousApps || hasSuBinary || hasBusyBox) {
            Timber.w("Root detected! isRooted: $isRooted, su: $hasSuBinary, busybox: $hasBusyBox")
            return true
        }

        return false
    }

    /**
     * Optional: Trigger a fatal crash or exit if root is detected and the policy mandates zero-tolerance.
     */
    fun enforceStrictNoRootPolicy() {
        if (isDeviceRooted()) {
            Timber.e("Strict No-Root Policy violated. Exiting application.")
            // In a real production scenario, you might want to show a dialog explaining why the app is exiting
            // before calling System.exit(0) or finishing the activity.
            throw SecurityException("This app cannot run on a rooted device.")
        }
    }
}
