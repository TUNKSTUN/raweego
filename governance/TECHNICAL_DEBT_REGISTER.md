# TECHNICAL_DEBT_REGISTER.md

## Purpose

Track known debt intentionally.

Technical debt is acceptable when visible.

Hidden debt is not.

---

# Classification

## Critical

Examples:

* Security vulnerabilities
* Data corruption risks
* Build instability

Target:

Immediate resolution

---

## High

Examples:

* Architecture violations
* Major duplication
* Performance bottlenecks

Target:

Next release cycle

---

## Medium

Examples:

* Complex code
* Legacy patterns
* Inconsistent abstractions

Target:

Scheduled refactor

---

## Low

Examples:

* Naming issues
* Documentation gaps
* Minor cleanup

Target:

Opportunistic improvements

---

# Debt Entry Template

## Title

## Category

## Severity

## Description

## Impact

## Proposed Solution

## Estimated Effort

## Owner

## Date Added

## Target Resolution

---

# Debt Review

Review debt:

* Every sprint
* Every major release
* Before architecture changes

Debt should either:

* Be fixed
* Be justified
* Be removed

Never ignored.
