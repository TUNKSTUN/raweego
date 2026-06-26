# ARCHITECTURE_PRINCIPLES.md

## Purpose

Architecture decisions must optimize for long-term maintainability.

---

# Principle 1

Features Own Their Logic

Avoid:

Shared dumping grounds.

Prefer:

```text
features/
    documents/
    playback/
    auth/
```

Feature ownership must be clear.

---

# Principle 2

Explicit Dependencies

Dependencies should be visible.

Avoid hidden service access.

Prefer dependency injection.

---

# Principle 3

Single Source of Truth

Mobile:

* Zustand
* TanStack Query

Backend:

* Service layer
* Repository layer

Avoid duplicated state.

---

# Principle 4

Domain First

Structure code around business capabilities.

Not around technical implementation details.

---

# Principle 5

Minimize Coupling

Every module should:

* Know less
* Depend less
* Break less

---

# Principle 6

Refactor Before Rewriting

Prefer incremental evolution.

Avoid large rewrites unless justified.
