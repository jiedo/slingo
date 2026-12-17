package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"slingo/core"
	"slingo/remote"
	"slingo/viz"
)

func TestRecordPathForMatch(t *testing.T) {
	cases := []struct {
		base    string
		matchID int
		want    string
	}{
		{"", 1, ""},
		{"battle.jsonl", 1, "battle_1.jsonl"},
		{"battle.jsonl", 2, "battle_2.jsonl"},
		{"replays/out", 3, "replays/out_3"},
	}
	for _, tc := range cases {
		if got := RecordPathForMatch(tc.base, tc.matchID); got != tc.want {
			t.Errorf("RecordPathForMatch(%q, %d) = %q, want %q", tc.base, tc.matchID, got, tc.want)
		}
	}
}

func TestRunMatchHeadless(t *testing.T) {
	cfg := MatchConfig{
		Seed:     42,
		Terrain:  "flat",
		Wind:     false,
		Bots:     []string{"sniper", "brawler"},
		TickMs:   0,
		MaxTicks: 120,
	}
	frames := 0
	res, err := RunMatch(context.Background(), cfg, nil, func(_ core.FrameSnapshot) {
		frames++
	}, nil)
	if err != nil {
		t.Fatalf("RunMatch failed: %v", err)
	}
	if res.Cancelled {
		t.Fatalf("expected match not cancelled")
	}
	if frames == 0 {
		t.Fatalf("expected emitted frames > 0")
	}
	if res.Ticks <= 0 {
		t.Fatalf("expected ticks > 0, got %d", res.Ticks)
	}
}

func TestSessionManagerRestartAndRecording(t *testing.T) {
	tmpDir := t.TempDir()
	recBase := filepath.Join(tmpDir, "battle.jsonl")

	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := MatchConfig{
		Terrain:  "hills",
		Wind:     true,
		Bots:     []string{"sniper", "dodger"},
		TickMs:   15,
		MaxTicks: 200,
	}
	mgr := NewSessionManager(defCfg, hub, remoteMgr, recBase)
	mgr.RegisterRoutes(hub.RegisterHandler)

	// Match #1: start via SessionManager
	st1, err := mgr.StartMatch(StartRequest{})
	if err != nil {
		t.Fatalf("StartMatch #1 failed: %v", err)
	}
	if st1.MatchID != 1 {
		t.Fatalf("expected match_id=1, got %d", st1.MatchID)
	}
	if st1.RecordPath != filepath.Join(tmpDir, "battle_1.jsonl") {
		t.Fatalf("unexpected record path: %s", st1.RecordPath)
	}

	// Let match #1 run a few ticks, then interrupt it by starting Match #2 via HTTP API
	time.Sleep(80 * time.Millisecond)

	handler := hub.Handler()

	// Check GET /api/meta
	metaRec := httptest.NewRecorder()
	handler.ServeHTTP(metaRec, httptest.NewRequest(http.MethodGet, "/api/meta", nil))
	if metaRec.Code != http.StatusOK {
		t.Fatalf("GET /api/meta status = %d", metaRec.Code)
	}

	// Start Match #2 via POST /api/match/start with custom config
	body := []byte(`{"bots":["brawler","scavenger"],"terrain":"flat","wind":false,"tick_ms":0,"max_ticks":60}`)
	startRec := httptest.NewRecorder()
	handler.ServeHTTP(startRec, httptest.NewRequest(http.MethodPost, "/api/match/start", bytes.NewReader(body)))
	if startRec.Code != http.StatusOK {
		t.Fatalf("POST /api/match/start status = %d, body=%s", startRec.Code, startRec.Body.String())
	}

	var startResp struct {
		OK     bool        `json:"ok"`
		Status MatchStatus `json:"status"`
	}
	if err := json.Unmarshal(startRec.Body.Bytes(), &startResp); err != nil {
		t.Fatalf("unmarshal start response: %v", err)
	}
	if !startResp.OK || startResp.Status.MatchID != 2 {
		t.Fatalf("unexpected start response: %+v", startResp)
	}

	// Wait for Match #2 (tick_ms=0, max_ticks=60) to finish cleanly
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.Status().State == "finished" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if st := mgr.Status(); st.State != "finished" {
		t.Fatalf("expected match #2 finished, got state=%s", st.State)
	}

	// Verify both per-match recording files exist and are non-empty
	for _, name := range []string{"battle_1.jsonl", "battle_2.jsonl"} {
		info, err := os.Stat(filepath.Join(tmpDir, name))
		if err != nil {
			t.Fatalf("expected recording file %s to exist: %v", name, err)
		}
		if info.Size() == 0 {
			t.Fatalf("expected recording file %s to be non-empty", name)
		}
	}

	// StopMatch should be idempotent
	stopRec := httptest.NewRecorder()
	handler.ServeHTTP(stopRec, httptest.NewRequest(http.MethodPost, "/api/match/stop", nil))
	if stopRec.Code != http.StatusOK {
		t.Fatalf("POST /api/match/stop status = %d", stopRec.Code)
	}
}

func TestRecoveryConfigValidationAndAPI(t *testing.T) {
	// Reject negative energy_regen
	badRegen := MatchConfig{
		Terrain:     "flat",
		Bots:        []string{"sniper"},
		EnergyRegen: -1,
	}
	if _, err := badRegen.Normalize(); err == nil {
		t.Fatalf("expected error for negative energy_regen")
	}

	// Reject negative repair_cost
	badCost := MatchConfig{
		Terrain:    "flat",
		Bots:       []string{"sniper"},
		RepairCost: -2,
	}
	if _, err := badCost.Normalize(); err == nil {
		t.Fatalf("expected error for negative repair_cost")
	}

	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := MatchConfig{
		Terrain:       "flat",
		Wind:          false,
		Bots:          []string{"sniper", "brawler"},
		TickMs:        0,
		MaxTicks:      40,
		EnergyRegen:   2,
		RepairEnabled: true,
		RepairCost:    2,
	}
	mgr := NewSessionManager(defCfg, hub, remoteMgr, "")
	mgr.RegisterRoutes(hub.RegisterHandler)
	handler := hub.Handler()

	// Override via HTTP API: disable energy regen (0), disable repair (false), custom repair_cost (4)
	body := []byte(`{"energy_regen":0,"repair_enabled":false,"repair_cost":4,"max_ticks":30}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/match/start", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/match/start status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		OK     bool        `json:"ok"`
		Status MatchStatus `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Status.Config.EnergyRegen != 0 {
		t.Fatalf("expected energy_regen=0, got %v", resp.Status.Config.EnergyRegen)
	}
	if resp.Status.Config.RepairEnabled {
		t.Fatalf("expected repair_enabled=false")
	}
	if resp.Status.Config.RepairCost != 4 {
		t.Fatalf("expected repair_cost=4, got %d", resp.Status.Config.RepairCost)
	}

	mgr.StopMatch()
}
