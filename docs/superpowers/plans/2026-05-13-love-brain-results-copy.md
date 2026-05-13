# Love Brain Results Copy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current report section titles and copy rendering with readable, type-aligned result copy for all 16 love brain types.

**Architecture:** Keep the current 16-type-owned result generation path in `internal/lovebrain`, rewrite the type-specific trigger/advice/task copy as final readable content, and render trigger scenes as a list in the frontend. The answer fingerprint still rotates variants within the same type, but no longer changes the content model.

**Tech Stack:** Go, embedded HTML, vanilla JavaScript, Go tests.

---

### Task 1: Lock in result-page copy behavior with tests

**Files:**
- Modify: `internal/lovebrain/lovebrain_test.go`
- Modify: `internal/web/server_test.go`

- [ ] Add a failing domain test asserting one type returns sentence-style trigger items, a readable advice paragraph, and three task items.
- [ ] Run the focused test and confirm it fails before implementation.
- [ ] Add a failing HTML test asserting the new section titles are present and the trigger container is a list.
- [ ] Run the focused web test and confirm it fails before implementation.

### Task 2: Replace 16-type result copy

**Files:**
- Modify: `internal/lovebrain/lovebrain_diagnosis_extras.go`

- [ ] Rewrite all 16 types' trigger alternates to use readable scene sentences.
- [ ] Rewrite all 16 types' advice extras to use warm, screenshot-friendly reminder sentences.
- [ ] Rewrite all 16 types' task pools so every item is a concrete, same-day action.
- [ ] Run the lovebrain test suite and confirm all tests pass.

### Task 3: Update frontend labels and trigger rendering

**Files:**
- Modify: `internal/web/assets/index.html`
- Modify: `internal/web/assets/static/app.js`
- Modify: `preview/lovebrain.html`
- Modify: `preview/app.js`

- [ ] Change the three visible section titles to the approved human-readable titles.
- [ ] Change the trigger container from a paragraph to a list in both embedded and preview HTML.
- [ ] Update the JS result rendering to render triggers as a list instead of slash-joined text.
- [ ] Run the full test suite and confirm everything stays green.
