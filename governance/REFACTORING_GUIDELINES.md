# REFACTORING_GUIDELINES.md

## Objective

Leave touched code better than it was found.

---

# Allowed Refactoring

While implementing work:

* Improve naming
* Remove dead code
* Simplify logic
* Improve typing
* Reduce duplication

---

# Dangerous Refactoring

Avoid:

* Large rewrites
* Framework migrations
* Architecture changes

without approval.

---

# AI Refactoring Rule

AI agents frequently over-refactor.

Before refactoring ask:

1. Does this improve maintainability?
2. Does it reduce complexity?
3. Does it align with architecture?

If not, do not refactor.

---

# Boy Scout Rule

Every commit should leave the codebase cleaner than before.

Even small improvements count.
