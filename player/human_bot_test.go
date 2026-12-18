package player_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"slingo/core"
	"slingo/engine"
	"slingo/player"
	"slingo/remote"
	"slingo/viz"
)

func TestMidMatchDynamicPlayerSpawnAndInput(t *testing.T) {
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := engine.MatchConfig{
		Terrain:     "flat",
		Wind:        false,
		Bots:        []string{"sniper", "brawler"},
		TickMs:      15,
		MaxTicks:    400,
		EnergyRegen: 2,
	}
	mgr := engine.NewSessionManager(defCfg, hub, remoteMgr, "")
	mgr.RegisterRoutes(hub.RegisterHandler)
	handler := hub.Handler()

	// Start a normal AI match first
	if _, err := mgr.StartMatch(engine.StartRequest{}); err != nil {
		t.Fatalf("StartMatch failed: %v", err)
	}
	defer mgr.StopMatch()

	time.Sleep(60 * time.Millisecond)

	// Dynamically spawn a human-controlled catapult mid-match
	spawnBody := []byte(`{"name":"HeroCar","pos":{"x":0,"y":0}}`)
	spawnRec := httptest.NewRecorder()
	handler.ServeHTTP(spawnRec, httptest.NewRequest(http.MethodPost, "/api/player/spawn", bytes.NewReader(spawnBody)))
	if spawnRec.Code != http.StatusOK {
		t.Fatalf("POST /api/player/spawn status=%d body=%s", spawnRec.Code, spawnRec.Body.String())
	}

	var spawnResp struct {
		OK       bool   `json:"ok"`
		PlayerID string `json:"player_id"`
		Name     string `json:"name"`
	}
	if err := json.Unmarshal(spawnRec.Body.Bytes(), &spawnResp); err != nil {
		t.Fatalf("unmarshal spawn resp: %v", err)
	}
	if !spawnResp.OK || spawnResp.PlayerID == "" || spawnResp.Name != "HeroCar" {
		t.Fatalf("unexpected spawn response: %+v", spawnResp)
	}

	// Send continuous wheel force + aim + fire action
	lf := 180.0
	rf := 180.0
	dir := 90.0
	elev := 35.0
	inPayload := player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &lf,
		RightWheelForce: &rf,
		AimDirection:    &dir,
		AimElevation:    &elev,
		PreferredAmmo:   "stone",
		Actions: []player.ActionRequest{
			{Name: "fire", Speed: 45},
		},
	}
	rawIn, _ := json.Marshal(inPayload)
	inRec := httptest.NewRecorder()
	handler.ServeHTTP(inRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawIn)))
	if inRec.Code != http.StatusOK {
		t.Fatalf("POST /api/player/input status=%d body=%s", inRec.Code, inRec.Body.String())
	}

	// Let simulation process several ticks
	time.Sleep(250 * time.Millisecond)

	// Inspect replay endpoint to confirm HeroCar appeared, moved, and fired
	repRec := httptest.NewRecorder()
	handler.ServeHTTP(repRec, httptest.NewRequest(http.MethodGet, "/api/replay", nil))
	if repRec.Code != http.StatusOK {
		t.Fatalf("GET /api/replay status=%d", repRec.Code)
	}

	lines := bytes.Split(bytes.TrimSpace(repRec.Body.Bytes()), []byte("\n"))
	foundHuman := false
	foundMoved := false
	foundFired := false
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		var snap core.FrameSnapshot
		if err := json.Unmarshal(line, &snap); err != nil {
			continue
		}
		for _, c := range snap.Catapults {
			if c.PlayerID == spawnResp.PlayerID && c.Controller == "human" {
				foundHuman = true
				if c.LeftWheelForce > 100 || c.Pos.X != 0 || c.Pos.Y != 0 {
					foundMoved = true
				}
			}
		}
		for _, ev := range snap.Events {
			if ev.Type == "fire" && ev.Actor == "HeroCar" {
				foundFired = true
			}
		}
	}

	if !foundHuman {
		t.Fatalf("expected HeroCar with controller=human in snapshots")
	}
	if !foundMoved {
		t.Fatalf("expected HeroCar to receive wheel force / move")
	}
	if !foundFired {
		t.Fatalf("expected HeroCar to auto-reload and fire")
	}
}

func TestSpawnAutoStartsMatchWhenIdle(t *testing.T) {
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := engine.MatchConfig{
		Terrain:  "flat",
		Wind:     false,
		Bots:     []string{"sniper"},
		TickMs:   20,
		MaxTicks: 100,
	}
	mgr := engine.NewSessionManager(defCfg, hub, remoteMgr, "")
	mgr.RegisterRoutes(hub.RegisterHandler)
	handler := hub.Handler()

	// Do NOT call StartMatch first; spawn while idle
	spawnRec := httptest.NewRecorder()
	handler.ServeHTTP(spawnRec, httptest.NewRequest(http.MethodPost, "/api/player/spawn", bytes.NewReader([]byte(`{"name":"SoloDriver"}`))))
	if spawnRec.Code != http.StatusOK {
		t.Fatalf("POST /api/player/spawn while idle failed: status=%d body=%s", spawnRec.Code, spawnRec.Body.String())
	}
	defer mgr.StopMatch()

	st := mgr.Status()
	if st.MatchID != 1 {
		t.Fatalf("expected auto-started match_id=1, got %d", st.MatchID)
	}
	if len(st.Config.HumanPlayers) != 1 || st.Config.HumanPlayers[0] != "SoloDriver" {
		t.Fatalf("unexpected human_players: %+v", st.Config.HumanPlayers)
	}
}
