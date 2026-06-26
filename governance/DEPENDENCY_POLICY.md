# DEPENDENCY_POLICY.md

## Philosophy

Every dependency becomes a maintenance responsibility.

Assume every package will eventually break.

---

# Before Adding A Dependency

Evaluate:

1. Problem solved
2. Existing alternatives
3. Maintenance activity
4. Community adoption
5. Security history
6. Bundle impact

---

# React Native

Prefer:

* Expo maintained libraries
* React Native maintained libraries

Avoid:

* Unmaintained packages
* Abandoned forks
* One-person projects

for critical functionality.

---

# Dependency Audit

Monthly review:

* Outdated packages
* Security vulnerabilities
* Deprecated packages
* Expo compatibility

---

# Removal Policy

Unused dependencies must be removed.

Do not retain packages "just in case".
