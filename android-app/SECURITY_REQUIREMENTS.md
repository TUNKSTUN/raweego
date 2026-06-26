# RaweeGo Security Requirements (OWASP MASVS Level 1)

This document outlines the required security controls for the RaweeGo Android Application, ensuring compliance with production-grade security and OWASP Mobile Application Security Verification Standard (MASVS).

## 1. Authentication & Session Management
- [x] Use Android Keystore for key generation and management.
- [x] Store access and refresh tokens exclusively in `EncryptedSharedPreferences`.
- [x] Never store secrets in plaintext `SharedPreferences` or `DataStore`.
- [ ] Implement automatic token refresh flows.
- [ ] Ensure complete token wipe upon user logout.

## 2. Network Security
- [x] Enforce HTTPS for all traffic using `network_security_config.xml`.
- [x] Disable cleartext traffic globally.
- [x] Implement Certificate Pinning using OkHttp `CertificatePinner`.
- [x] Never embed AI API keys in the app; route requests through the Go backend.
- [x] Sign API requests to verify caller authenticity.

## 3. Storage & Data Security
- [x] Use `SQLCipher` for Room database encryption (History, Bookmarks, Metadata).
- [x] Store downloaded and cached audio exclusively in Internal Storage (`Context.filesDir`).
- [x] Implement an Audio Cache Manager with expiration policies.
- [x] Never request `READ_EXTERNAL_STORAGE` or `WRITE_EXTERNAL_STORAGE`.

## 4. Document Security
- [x] Validate uploaded documents by MIME type and file extension (PDF, EPUB, DOCX).
- [x] Enforce file size limits before processing.
- [x] Validate magic bytes to reject malicious files (APK, EXE, ZIP).

## 5. Logging & Telemetry
- [x] Use `Timber` for all logging.
- [x] Disable all debug logging in Release builds (`BuildConfig.DEBUG`).
- [x] Never log PII, tokens, passwords, document text, or raw AI responses.

## 6. Runtime Protection & Integrity
- [x] Implement Root Detection (SU, Busybox, root management apps) using `RootBeer`.
- [x] Integrate RASP (Runtime Application Self-Protection) using `talsec freeRASP`.
- [x] Detect hooks, debuggers, emulators, and tampered APK signatures.
- [x] Integrate Google Play Integrity API for backend session validation.

## 7. Build Obfuscation & Hardening
- [x] Enable R8 code shrinking and obfuscation (`isMinifyEnabled = true`).
- [x] Apply stringent Proguard rules to obfuscate domain and presentation logic.
- [x] Maintain precise keep rules for Hilt, Retrofit, Room, and Media3.

## 8. Biometric Authentication
- [x] Implement `BiometricPrompt` for accessing downloaded/premium content.
- [x] Require re-authentication before destructive or sensitive actions.

## 9. CI/CD & Dependency Security
- [x] Enforce automated static analysis (`ktlint`, `detekt`).
- [x] Scan dependencies and containers using `Trivy` and OSV Scanner.
- [x] Maintain automated dependency updates using Dependabot.
- [x] Enforce unit tests before build artifacts are generated.

## 10. Permissions
- [x] Apply the principle of least privilege.
- [x] Required: `INTERNET`, `POST_NOTIFICATIONS`, `FOREGROUND_SERVICE_MEDIA_PLAYBACK`.
- [x] Removed/Banned: `READ_EXTERNAL_STORAGE`, `WRITE_EXTERNAL_STORAGE`, `READ_CONTACTS`, `CAMERA`.
