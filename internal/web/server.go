package web

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"

	"undo/internal/lovebrain"
)

//go:embed assets/index.html assets/static/*
var assets embed.FS

func NewServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/lovebrain/questions", handleLoveBrainQuestions)
	mux.HandleFunc("/api/lovebrain/score", handleLoveBrainScore)
	mux.HandleFunc("/api/admin/stats", handleAdminStats)
	mux.HandleFunc("/api/admin/complete", handleAdminComplete)

	staticFS, err := fs.Sub(assets, "assets/static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		getStatsStore().RecordPageView()

		content, err := assets.ReadFile("assets/index.html")
		if err != nil {
			http.Error(w, "failed to load app", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(content)
	})

	return mux
}

func handleLoveBrainQuestions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": lovebrain.Questions()})
}

func handleLoveBrainScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Answers map[string]string `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if len(payload.Answers) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "answers are required"})
		return
	}

	answers := make(map[int]string, len(payload.Answers))
	for rawID, answer := range payload.Answers {
		id, err := strconv.Atoi(rawID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "answer ids must be numbers"})
			return
		}
		answers[id] = answer
	}

	result, err := lovebrain.Score(answers)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func handleAdminStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	snap := getStatsStore().Snapshot()
	writeJSON(w, http.StatusOK, map[string]int64{
		"pageViews":        snap.PageViews,
		"completedReports": snap.CompletedReports,
	})
}

func handleAdminComplete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	getStatsStore().RecordCompletion()
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
