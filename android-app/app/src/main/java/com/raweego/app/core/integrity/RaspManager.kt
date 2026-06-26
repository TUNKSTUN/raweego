package com.raweego.app.core.integrity

import android.content.Context
import com.aheaditec.talsec_security.security.api.Talsec
import com.aheaditec.talsec_security.security.api.TalsecConfig
import com.aheaditec.talsec_security.security.api.ThreatListener
import timber.log.Timber

/**
 * Initializes and manages Runtime Application Self-Protection (RASP) using talsec freeRASP.
 */
object RaspManager {

    fun init(context: Context) {
        // Build the Talsec Configuration using the new Builder API (v18+)
        val config = TalsecConfig.Builder(
            "com.raweego.app",
            arrayOf(
                // Provide valid dummy Base64 strings to prevent crashes in development
                "47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=", // Valid SHA-256 dummy base64
                "47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU="
            )
        )
            .watcherMail("security@raweego.com")
            .supportedAlternativeStores(arrayOf("com.android.vending")) // Google Play
            .prod(true) // Set to false if testing in debug builds
            .build()

        // Register the ThreatListener to catch security incidents
        val threatListener = object : ThreatListener.ThreatDetected() {
            override fun onRootDetected() = handleThreat("Root detected by RASP")
            override fun onDebuggerDetected() = handleThreat("Debugger attached")
            override fun onEmulatorDetected() = handleThreat("Running on an emulator")
            override fun onTamperDetected() = handleThreat("App signature was tampered")
            override fun onUntrustedInstallationSourceDetected() = handleThreat("Installed from unknown source")
            override fun onHookDetected() = handleThreat("Hooking framework detected (Frida, Xposed, etc)")
            override fun onDeviceBindingDetected() = handleThreat("Device binding failed")
            override fun onObfuscationIssuesDetected() = handleThreat("Obfuscation issues detected")
            // New in v18+
            // override fun onPasscodeDetected() = handleThreat("Passcode issues detected")
        }
        
        ThreatListener(threatListener).registerListener(context)

        // Start Talsec RASP
        Talsec.start(context, config)
        Timber.d("RASP (talsec) initialized successfully.")
    }

    private fun handleThreat(message: String) {
        Timber.e("SECURITY INCIDENT DETECTED: $message")
        // In a production app with high security requirements, you might want to force close the app 
        // when tampering or hooking is detected:
        // System.exit(0)
    }
}
