# CODE_QUALITY_STANDARDS.md

## Goal

Code should be understandable by an engineer unfamiliar with the repository.

The repository prioritizes:

1. Readability
2. Maintainability
3. Predictability
4. Testability

Over:

1. Cleverness
2. Micro-optimizations
3. Abstraction for abstraction's sake

---

# Naming Standards

Bad:

```typescript
const d = data;
const x = result;
```

Good:

```typescript
const documentMetadata = data;
const processingResult = result;
```

Names should communicate intent.

---

# Function Standards

Functions should:

* Do one thing
* Be easy to test
* Have explicit inputs
* Have explicit outputs

Avoid:

God functions

Massive handlers

Large service methods

---

# File Standards

Prefer:

300 lines or less

Review:

500+ lines

Refactor:

1000+ lines

Exceptions require justification.

---

# Comments

Code should explain HOW.

Comments should explain WHY.

Avoid:

```typescript
// increment count
count++;
```

Prefer meaningful reasoning.

---

# Duplication

Rule:

Duplicate once → acceptable

Duplicate twice → investigate

Duplicate three times → extract

Do not prematurely abstract.
