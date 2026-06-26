# AI_PRE_COMMIT_CHECKLIST.md

## Purpose

This checklist must be executed before every commit, merge request, or pull request.

The objective is to prevent:

* Broken builds
* AI-generated clutter
* Technical debt accumulation
* Architecture drift
* Security issues
* Incomplete implementations

Passing tests alone does not satisfy this checklist.

---

# Step 1 — Requirements Validation

Verify:

* Requirements fully implemented
* Edge cases considered
* Error handling implemented
* Loading states implemented
* Empty states implemented
* Success states implemented

Questions:

* Does the implementation solve the original problem?
* Does it solve the root cause?
* Is any workaround still present?

---

# Step 2 — Build Validation

Backend:

```bash
go build ./...
go test ./...
```

Mobile:

```bash
npm run typecheck
npm run lint
npm run test
expo prebuild --clean
```

Verify:

* Android build succeeds
* iOS build succeeds
* No warnings introduced

---

# Step 3 — Code Quality Review

Check:

* Dead code removed
* Duplicate code removed
* Unused imports removed
* Unused dependencies removed
* Debug code removed
* Console logs removed
* Temporary comments removed

Reject commits containing:

TODO
FIXME
HACK
TEMP

unless explicitly approved.

---

# Step 4 — Architecture Review

Verify:

* No new architectural violations
* No circular dependencies
* No feature leakage
* No cross-layer violations
* Existing patterns respected

---

# Step 5 — Security Review

Verify:

* No secrets committed
* No credentials committed
* No API keys committed
* No unsafe input handling
* No privilege escalation risks

---

# Step 6 — Documentation Review

Verify:

* Relevant docs updated
* Architecture changes documented
* Breaking changes documented

Do not create unnecessary documentation.

---

# Step 7 — Technical Debt Review

Ask:

* Did this change introduce debt?
* Did this change remove debt?
* Can nearby debt be cleaned safely?

Record unresolved debt.
