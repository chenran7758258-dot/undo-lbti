package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func withStatsFile(t *testing.T) string {
	t.Helper()
	statsPath := filepath.Join(t.TempDir(), "admin-stats.json")
	t.Setenv("LBTI_STATS_FILE", statsPath)
	resetStatsStoreForTest()
	t.Cleanup(resetStatsStoreForTest)
	return statsPath
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	if strings.TrimSpace(string(body)) != "ok" {
		t.Fatalf("expected body ok, got %q", string(body))
	}
}

func TestRootServesAppShell(t *testing.T) {
	withStatsFile(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	content := string(body)
	checks := []string{
		"恋爱脑体检中心",
		"Love Brain Type Indicator",
		"开始体检",
		"上一题",
		"我要测得更准一点",
		"关系类型报告",
		"重新体检",
		"管理视角",
		"首页",
		"测试",
		"类型库",
		"你最容易上头的时候",
		"给你的提醒",
		"今天先练这个",
		"<ul class=\"symptom-list\" id=\"loveBrainTriggers\">",
	}
	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Fatalf("expected body to contain %q, got %q", check, content)
		}
	}

	forbidden := []string{
		"赛博清醒锤",
		"我要找他",
		"今日拦截",
		"累计锤击",
		"连续清醒",
		"下头战报",
		"保存今日战报",
		"我又想找 TA 了",
		"保存体检报告",
	}
	for _, check := range forbidden {
		if strings.Contains(content, check) {
			t.Fatalf("expected body not to contain %q", check)
		}
	}
}

func TestLoveBrainQuestionsAPI(t *testing.T) {
	withStatsFile(t)
	req := httptest.NewRequest(http.MethodGet, "/api/lovebrain/questions", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var payload struct {
		Questions []struct {
			ID       int    `json:"id"`
			Text     string `json:"text"`
			Extended bool   `json:"extended"`
			Options  []struct {
				Key  string `json:"key"`
				Text string `json:"text"`
			} `json:"options"`
		} `json:"questions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(payload.Questions) != 28 {
		t.Fatalf("expected 28 questions, got %d", len(payload.Questions))
	}
	if payload.Questions[0].Text != "当亲密关系里的消息没有及时回复时，你通常会？" {
		t.Fatalf("unexpected first question %q", payload.Questions[0].Text)
	}
	if !payload.Questions[20].Extended {
		t.Fatal("expected question 21 to be extended")
	}
	if len(payload.Questions[0].Options) != 4 {
		t.Fatalf("expected 4 options, got %d", len(payload.Questions[0].Options))
	}
}

func TestLoveBrainScoreAPI(t *testing.T) {
	withStatsFile(t)
	answers := make(map[string]string)
	for id := 1; id <= 28; id++ {
		answers[strconv.Itoa(id)] = "A"
	}
	body, err := json.Marshal(map[string]any{"answers": answers})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/lovebrain/score", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var payload struct {
		Code          string   `json:"code"`
		Diagnosis     string   `json:"diagnosis"`
		Concentration int      `json:"concentration"`
		Tasks         []string `json:"selfRescueTasks"`
		Strengths     []string `json:"relationshipStrengths"`
		BlindSpots    []string `json:"blindSpots"`
		Summary       string   `json:"summary"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if payload.Code != "L-F-P-R" {
		t.Fatalf("expected L-F-P-R, got %s", payload.Code)
	}
	if payload.Diagnosis != "高投入剧情型理想派" {
		t.Fatalf("unexpected diagnosis %q", payload.Diagnosis)
	}
	if payload.Concentration < 93 {
		t.Fatalf("expected high concentration, got %d", payload.Concentration)
	}
	if len(payload.Tasks) == 0 {
		t.Fatal("expected self-rescue tasks")
	}
	if len(payload.Strengths) == 0 || len(payload.BlindSpots) == 0 {
		t.Fatal("expected richer report sections")
	}
	if payload.Summary == "" {
		t.Fatal("expected summary")
	}
}

func TestLoveBrainScoreAPIRejectsBadInput(t *testing.T) {
	withStatsFile(t)
	req := httptest.NewRequest(http.MethodPost, "/api/lovebrain/score", strings.NewReader(`{"answers":{"1":"Z"}}`))
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestAdminStatsAPI(t *testing.T) {
	statsPath := withStatsFile(t)
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootRec := httptest.NewRecorder()
	NewServer().ServeHTTP(rootRec, rootReq)

	completeReq := httptest.NewRequest(http.MethodPost, "/api/admin/complete", nil)
	completeRec := httptest.NewRecorder()
	NewServer().ServeHTTP(completeRec, completeReq)

	req := httptest.NewRequest(http.MethodGet, "/api/admin/stats", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var payload struct {
		PageViews        int `json:"pageViews"`
		CompletedReports int `json:"completedReports"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.PageViews < 1 {
		t.Fatalf("expected pageViews >= 1, got %d", payload.PageViews)
	}
	if payload.CompletedReports != 1 {
		t.Fatalf("expected completedReports 1, got %d", payload.CompletedReports)
	}

	if _, err := os.Stat(statsPath); err != nil {
		t.Fatalf("expected persisted stats file: %v", err)
	}
}

func TestAdminStatsPersistAcrossServerRebuild(t *testing.T) {
	statsPath := withStatsFile(t)

	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootRec := httptest.NewRecorder()
	NewServer().ServeHTTP(rootRec, rootReq)

	completeReq := httptest.NewRequest(http.MethodPost, "/api/admin/complete", nil)
	completeRec := httptest.NewRecorder()
	NewServer().ServeHTTP(completeRec, completeReq)

	resetStatsStoreForTest()

	req := httptest.NewRequest(http.MethodGet, "/api/admin/stats", nil)
	rec := httptest.NewRecorder()
	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	var payload struct {
		PageViews        int `json:"pageViews"`
		CompletedReports int `json:"completedReports"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.PageViews != 1 {
		t.Fatalf("expected persisted pageViews 1, got %d", payload.PageViews)
	}
	if payload.CompletedReports != 1 {
		t.Fatalf("expected persisted completedReports 1, got %d", payload.CompletedReports)
	}
	if _, err := os.Stat(statsPath); err != nil {
		t.Fatalf("expected persisted stats file: %v", err)
	}
}

func TestStaticAssetsServed(t *testing.T) {
	withStatsFile(t)
	paths := []string{"/static/app.css", "/static/app.js"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()

			NewServer().ServeHTTP(rec, req)

			resp := rec.Result()
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
			}
		})
	}
}

func TestLoveBrainStylesArePresent(t *testing.T) {
	withStatsFile(t)
	req := httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	styles := string(body)
	checks := []string{
		".mbti-shell",
		".page-panel",
		".page-panel.is-active",
		".type-scale",
		".lovebrain-section",
		".lovebrain-quiz",
		".quiz-option",
		".lovebrain-result",
		".concentration-badge",
	}
	for _, check := range checks {
		if !strings.Contains(styles, check) {
			t.Fatalf("expected styles to contain %q", check)
		}
	}
}

func TestAppShellSupportsLoveBrainQuizFlow(t *testing.T) {
	withStatsFile(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	content := string(body)
	checks := []string{
		"id=\"previousLoveBrain\"",
		"id=\"loveBrainQuestion\"",
		"id=\"loveBrainOptions\"",
		"id=\"showHomePage\"",
		"id=\"showTestPage\"",
		"id=\"showTypesPage\"",
	}
	for _, check := range checks {
		if !strings.Contains(content, check) {
			t.Fatalf("expected app shell to contain %q", check)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/static/app.js", nil)
	rec = httptest.NewRecorder()

	NewServer().ServeHTTP(rec, req)

	resp = rec.Result()
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	script := string(body)
	checks = []string{
		"loveBrainStorageKey",
		"loadLoveBrainQuestions",
		"scoreLoveBrain",
		"renderLoveBrainResult",
		"startExtendedLoveBrainTest",
		"goToPreviousLoveBrainQuestion",
		"navigateToPage",
		"loadAdminStats",
	}
	for _, check := range checks {
		if !strings.Contains(script, check) {
			t.Fatalf("expected app script to contain %q", check)
		}
	}

	forbidden := []string{"hammerButton", "buttonVariants", "赛博清醒锤"}
	for _, check := range forbidden {
		if strings.Contains(script, check) {
			t.Fatalf("expected app script not to contain %q", check)
		}
	}
}
