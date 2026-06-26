# AI_AGENT_RULES.md

# Purpose

This document defines the engineering standards, quality gates, review expectations, and continuous improvement requirements for all contributors, including AI coding agents.

Every AI agent must read and follow this document before making code changes.

This repository prioritizes maintainability, correctness, simplicity, scalability, and long-term ownership over rapid feature delivery.

The goal is not to merely make code work.

The goal is to leave the codebase in a better state after every change.

---

# Core Engineering Philosophy

Every change must satisfy the following principles:

1. Solve the root cause rather than symptoms.
2. Prefer simplicity over cleverness.
3. Prioritize maintainability over short-term speed.
4. Reduce technical debt whenever possible.
5. Avoid introducing new architectural inconsistencies.
6. Leave touched code cleaner than it was found.
7. Optimize for future contributors.
8. Build for long-term ownership.
9. Favor explicit code over magic.
10. Prefer standard solutions over custom frameworks.

---

# Required Workflow

Before making changes:

1. Read relevant documentation.
2. Understand architecture.
3. Understand existing implementation.
4. Identify root causes.
5. Produce implementation plan.
6. Execute changes.
7. Refactor touched areas.
8. Verify functionality.
9. Run quality checks.
10. Update documentation.

Never start coding before understanding the existing implementation.

---

# Mandatory Pre-Implementation Review

Before modifying any file:

Review:

* Related services
* Related components
* Related screens
* Related API contracts
* Related database structures
* Existing patterns

Avoid creating duplicate implementations.

Always extend existing architecture when appropriate.

---

# Continuous Refinement Policy

Every task is also a refinement task.

Whenever code is modified:

Evaluate:

* Code quality
* Readability
* Complexity
* Duplication
* Architecture alignment

Improve nearby code where practical.

Do not perform unrelated rewrites.

Perform focused improvements.

---

# AI Boilerplate Cleanup Policy

AI-generated code frequently introduces:

* Duplicate abstractions
* Generic helper functions
* Unused utilities
* Excessive comments
* Unnecessary wrappers
* Poor naming
* Dead state variables
* Redundant hooks

All newly touched code must be reviewed for AI-generated artifacts.

Remove:

* Unused code
* Dead code
* Placeholder code
* Fake TODOs
* Generic helper layers without value
* Redundant abstractions

Prefer clear implementations.

---

# Rapid Fix Cleanup Policy

Temporary fixes frequently accumulate.

When working in an area:

Identify:

* Hotfixes
* Temporary patches
* Legacy workarounds
* Migration leftovers
* Disabled code

Evaluate whether they remain necessary.

Remove obsolete workarounds.

Document remaining ones.

---

# React Native Standards

All mobile code must follow:

## Architecture

Feature-based structure.

Avoid:

```text
utils/
helpers/
misc/
common/
```

catch-all folders.

Prefer:

```text
features/
components/
services/
hooks/
providers/
```

with clear ownership.

---

## State Management

Use:

* Zustand
* TanStack Query

Avoid:

* Deep prop drilling
* Excessive context usage
* Duplicate state

Server state must not be stored in local state.

---

## Components

Components must:

* Have single responsibility
* Be reusable
* Be typed
* Support themes
* Support accessibility

Avoid:

Massive component files.

Split responsibilities appropriately.

---

## Styling

Requirements:

* Theme driven
* Token driven
* No hardcoded colors
* No duplicated spacing systems

Use shared design tokens.

---

## Performance

Review:

* Memoization
* FlatList optimization
* Image rendering
* Navigation performance
* Audio rendering performance

Avoid premature optimization.

Address real bottlenecks.

---

## Accessibility

Every screen must support:

* Screen readers
* Dynamic text sizing
* Proper labels
* Accessible touch targets

Accessibility is not optional.

---

# Go Backend Standards

---

## Package Design

Prefer:

```text
internal/
cmd/
pkg/
```

Clear package ownership.

Avoid circular dependencies.

Keep packages focused.

---

## Service Design

Services should:

* Have clear responsibilities
* Follow dependency injection
* Be testable
* Avoid global state

---

## Error Handling

Errors must:

* Include context
* Be actionable
* Be logged appropriately

Avoid:

```go
return err
```

without context.

Prefer:

```go
return fmt.Errorf("failed to process document: %w", err)
```

---

## Logging

Use structured logging.

Include:

* request id
* user id
* document id
* operation

Avoid debug-style logs in production code.

---

## Concurrency

Review:

* Goroutines
* Channels
* Context cancellation
* Resource cleanup

Prevent:

* Goroutine leaks
* Deadlocks
* Race conditions

---

## Database Access

Queries must:

* Be explicit
* Be indexed appropriately
* Avoid N+1 patterns

Review performance implications.

---

# Dependency Management Policy

Before adding dependencies:

Determine:

1. Why it is needed.
2. Existing alternatives.
3. Maintenance status.
4. Community adoption.
5. Security implications.
6. Bundle impact.

Do not add packages for trivial functionality.

Prefer existing platform capabilities.

---

# Security Requirements

Review:

* Secrets
* Tokens
* Authentication
* Authorization
* File uploads
* User input

Never commit:

* Credentials
* API keys
* Secrets
* Tokens

Validate all user input.

---

# Documentation Requirements

Update documentation when:

* Architecture changes
* APIs change
* Folder structures change
* Major workflows change

Documentation is part of the deliverable.

---

# Technical Debt Management

When debt is discovered:

Classify:

## Critical

Security

Data loss

Major architecture violations

## Medium

Code duplication

Poor abstractions

Complexity

## Low

Naming

Formatting

Minor cleanup

Document debt that cannot be addressed immediately.

---

# Pre-Commit Quality Gate

Before committing:

Verify:

* Build succeeds
* Tests pass
* Lint passes
* Types pass
* No dead code introduced
* No duplicate implementations introduced
* Documentation updated
* No secrets committed
* No temporary debug code remains

---

# Definition of Done

A task is only complete when:

* Requirements implemented
* Code reviewed
* Architecture reviewed
* Refactoring performed
* Documentation updated
* Quality checks pass
* Technical debt assessed

Working code alone does not constitute completion.

The repository should be more maintainable after every completed task than before it.
