# SECURITY_REQUIREMENTS.md

## Security Principles

Security is a default requirement.

Not an optional enhancement.

---

# Authentication

Requirements:

* JWT validation
* Token expiration
* Refresh token rotation
* Secure storage

---

# Secrets

Never commit:

* API keys
* Tokens
* Credentials
* Private certificates

Use:

```text
.env.local
.env.dev
.env.staging
.env.production
```

---

# Input Validation

Validate:

* Request bodies
* Query params
* Headers
* Uploaded files

Never trust client input.

---

# File Uploads

Verify:

* File type
* File size
* Content validation

Reject suspicious uploads.

---

# Logging

Never log:

* Passwords
* Tokens
* Secrets
* Personal data

Logs should be safe to export.

---

# Mobile

Use:

* SecureStore
* Keychain
* Keystore

Avoid storing sensitive data in AsyncStorage.
