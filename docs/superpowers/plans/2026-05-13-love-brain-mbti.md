# Love Brain MBTI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the `恋爱脑体检中心` quiz inside the existing `undo` Go web app.

**Architecture:** Add a focused `internal/lovebrain` package for question data and scoring, expose JSON endpoints from `internal/web`, and enhance the existing single-page frontend with a quiz/report flow that can route users into the current `赛博清醒锤`. The backend owns scoring so it can be unit-tested with Go before wiring UI behavior.

**Tech Stack:** Go `net/http`, embedded static assets, vanilla HTML/CSS/JavaScript, browser `localStorage`.

---

### Task 1: Add Love Brain Domain Tests

**Files:**
- Create: `internal/lovebrain/lovebrain_test.go`
- Create: `internal/lovebrain/lovebrain.go`

- [ ] **Step 1: Write failing domain tests**

```go
package lovebrain

import "testing"

func TestQuestionsIncludeStandardAndExtendedSets(t *testing.T) {
	questions := Questions()
	if len(questions) != 28 {
		t.Fatalf("expected 28 questions, got %d", len(questions))
	}
	if questions[0].ID != 1 || questions[19].ID != 20 || questions[27].ID != 28 {
		t.Fatalf("unexpected question ids: first=%d twentieth=%d last=%d", questions[0].ID, questions[19].ID, questions[27].ID)
	}
	if !questions[20].Extended {
		t.Fatalf("expected question 21 to be extended")
	}
}

func TestAllAAnswersProduceHighRiskSelfScriptType(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		answers[question.ID] = "A"
	}
	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score all A answers: %v", err)
	}
	if result.Code != "L-F-P-R" {
		t.Fatalf("expected L-F-P-R, got %s", result.Code)
	}
	if result.Diagnosis != "自我攻略型舔狗编剧" {
		t.Fatalf("unexpected diagnosis %q", result.Diagnosis)
	}
	if result.Concentration < 93 {
		t.Fatalf("expected ICU concentration, got %d", result.Concentration)
	}
}

func TestAllDAnswersProduceClearBoundaryType(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		answers[question.ID] = "D"
	}
	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score all D answers: %v", err)
	}
	if result.Code != "C-D-B-S" {
		t.Fatalf("expected C-D-B-S, got %s", result.Code)
	}
	if result.Diagnosis != "冷血恋爱防火墙" {
		t.Fatalf("unexpected diagnosis %q", result.Diagnosis)
	}
	if result.Concentration > 24 {
		t.Fatalf("expected low concentration, got %d", result.Concentration)
	}
}

func TestScoreRejectsMissingRequiredAnswers(t *testing.T) {
	_, err := Score(map[int]string{1: "A"})
	if err == nil {
		t.Fatal("expected missing answers to fail")
	}
}
```

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/lovebrain`

Expected: FAIL because `internal/lovebrain` has no implementation yet.

- [ ] **Step 3: Implement questions, diagnosis data, and scoring**

Create `internal/lovebrain/lovebrain.go` with exported `Question`, `Option`, `Result`, `Questions`, and `Score`.

- [ ] **Step 4: Run domain tests**

Run: `go test ./internal/lovebrain`

Expected: PASS.

### Task 2: Add Love Brain API Tests

**Files:**
- Modify: `internal/web/server_test.go`
- Modify: `internal/web/server.go`

- [ ] **Step 1: Add failing HTTP tests**

Add tests for:

- `GET /api/lovebrain/questions` returns 28 questions.
- `POST /api/lovebrain/score` returns `L-F-P-R` for all `A`.
- `POST /api/lovebrain/score` returns `400` for malformed input.

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/web`

Expected: FAIL because the API routes do not exist.

- [ ] **Step 3: Implement API routes**

Add JSON handlers to `internal/web/server.go` using `internal/lovebrain`.

- [ ] **Step 4: Run web tests**

Run: `go test ./internal/web`

Expected: PASS.

### Task 3: Add App Shell for Quiz

**Files:**
- Modify: `internal/web/server_test.go`
- Modify: `internal/web/assets/index.html`

- [ ] **Step 1: Add failing shell assertions**

Assert the app shell contains:

- `恋爱脑体检中心`
- `开始体检`
- `我要测得更准一点`
- `恋爱脑体检报告`
- `我又想找 TA 了`

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/web`

Expected: FAIL because the shell has no quiz markup.

- [ ] **Step 3: Add semantic quiz/report markup**

Add intro, quiz, result, extended-test, and rescue sections without removing the existing hammer/report sections.

- [ ] **Step 4: Run web tests**

Run: `go test ./internal/web`

Expected: PASS.

### Task 4: Add Frontend Quiz Logic

**Files:**
- Modify: `internal/web/server_test.go`
- Modify: `internal/web/assets/static/app.js`

- [ ] **Step 1: Add failing static script assertions**

Assert `/static/app.js` contains:

- `loveBrainStorageKey`
- `loadLoveBrainQuestions`
- `scoreLoveBrain`
- `renderLoveBrainResult`
- `startExtendedLoveBrainTest`

- [ ] **Step 2: Run tests and verify failure**

Run: `go test ./internal/web`

Expected: FAIL because the script has no quiz logic.

- [ ] **Step 3: Implement quiz state, API calls, and report rendering**

Use `fetch` to load questions and score answers. Persist progress in `localStorage`.

- [ ] **Step 4: Run web tests**

Run: `go test ./internal/web`

Expected: PASS.

### Task 5: Style the Experience

**Files:**
- Modify: `internal/web/assets/static/app.css`

- [ ] **Step 1: Add accessible responsive styles**

Use the existing dark visual language, standard spacing values, and established tokens. Keep backgrounds for interaction/status surfaces rather than decorative card noise.

- [ ] **Step 2: Run all Go tests**

Run: `go test ./...`

Expected: PASS.

### Task 6: Final Verification

**Files:**
- Inspect: `README.md`
- Modify if needed: `README.md`

- [ ] **Step 1: Run full test suite**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 2: Run local server smoke test if needed**

Run: `go run ./cmd/undo`

Expected: server listens on `:8080` and serves `/`, `/api/lovebrain/questions`, and `/api/lovebrain/score`.

- [ ] **Step 3: Document changes**

If user-facing run instructions changed, update `README.md`; otherwise leave it untouched.

