package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type adminStats struct {
	PageViews        int64 `json:"pageViews"`
	CompletedReports int64 `json:"completedReports"`
}

type statsStore struct {
	mu   sync.Mutex
	path string
	data adminStats
}

var (
	statsStoreMu       sync.Mutex
	globalStatsStore   *statsStore
	defaultStatsPath   = filepath.Join("data", "admin-stats.json")
)

func getStatsStore() *statsStore {
	statsStoreMu.Lock()
	defer statsStoreMu.Unlock()

	if globalStatsStore != nil {
		return globalStatsStore
	}

	store := &statsStore{path: statsFilePath()}
	store.load()
	globalStatsStore = store
	return globalStatsStore
}

func resetStatsStoreForTest() {
	statsStoreMu.Lock()
	defer statsStoreMu.Unlock()
	globalStatsStore = nil
}

func statsFilePath() string {
	if custom := os.Getenv("LBTI_STATS_FILE"); custom != "" {
		return custom
	}
	return defaultStatsPath
}

func (store *statsStore) Snapshot() adminStats {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.data
}

func (store *statsStore) RecordPageView() {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.data.PageViews++
	store.persist()
}

func (store *statsStore) RecordCompletion() {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.data.CompletedReports++
	store.persist()
}

func (store *statsStore) load() {
	raw, err := os.ReadFile(store.path)
	if err != nil {
		return
	}
	var payload adminStats
	if json.Unmarshal(raw, &payload) == nil {
		store.data = payload
	}
}

func (store *statsStore) persist() {
	if err := os.MkdirAll(filepath.Dir(store.path), 0o755); err != nil {
		return
	}
	raw, err := json.MarshalIndent(store.data, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(store.path, raw, 0o644)
}
