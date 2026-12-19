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

func TestPlayerTurretLockAndToggle(t *testing.T) {
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := engine.MatchConfig{
		Terrain:     "flat",
		Wind:        false,
		Bots:        []string{"sniper"},
		TickMs:      15,
		MaxTicks:    400,
		EnergyRegen: 2,
	}
	mgr := engine.NewSessionManager(defCfg, hub, remoteMgr, "")
	mgr.RegisterRoutes(hub.RegisterHandler)
	handler := hub.Handler()

	if _, err := mgr.StartMatch(engine.StartRequest{}); err != nil {
		t.Fatalf("StartMatch failed: %v", err)
	}
	defer mgr.StopMatch()

	time.Sleep(50 * time.Millisecond)

	// Spawn a human player; turret should be locked to driving direction by default
	spawnBody := []byte(`{"name":"LockTester","pos":{"x":0,"y":0}}`)
	spawnRec := httptest.NewRecorder()
	handler.ServeHTTP(spawnRec, httptest.NewRequest(http.MethodPost, "/api/player/spawn", bytes.NewReader(spawnBody)))
	if spawnRec.Code != http.StatusOK {
		t.Fatalf("spawn status=%d body=%s", spawnRec.Code, spawnRec.Body.String())
	}
	var spawnResp struct {
		PlayerID string `json:"player_id"`
	}
	if err := json.Unmarshal(spawnRec.Body.Bytes(), &spawnResp); err != nil {
		t.Fatalf("unmarshal spawn resp: %v", err)
	}

	// Turn in place with differential wheel forces while turret is locked (no aim commands needed)
	lf := 180.0
	rf := -180.0
	rawTurn, _ := json.Marshal(player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &lf,
		RightWheelForce: &rf,
	})
	turnRec := httptest.NewRecorder()
	handler.ServeHTTP(turnRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawTurn)))
	if turnRec.Code != http.StatusOK {
		t.Fatalf("turn input status=%d", turnRec.Code)
	}

	time.Sleep(220 * time.Millisecond)

	getLatestPlayer := func() (core.CatapultSnapshot, bool) {
		repRec := httptest.NewRecorder()
		handler.ServeHTTP(repRec, httptest.NewRequest(http.MethodGet, "/api/replay", nil))
		lines := bytes.Split(bytes.TrimSpace(repRec.Body.Bytes()), []byte("\n"))
		for i := len(lines) - 1; i >= 0; i-- {
			var snap core.FrameSnapshot
			if err := json.Unmarshal(lines[i], &snap); err != nil {
				continue
			}
			for _, c := range snap.Catapults {
				if c.PlayerID == spawnResp.PlayerID {
					return c, true
				}
			}
		}
		return core.CatapultSnapshot{}, false
	}

	cLocked, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found in snapshots")
	}
	if !cLocked.TurretLocked {
		t.Fatalf("expected human player to have turret_locked=true by default")
	}
	diffLocked := cLocked.AimDirection - cLocked.Direction
	if diffLocked < -180 {
		diffLocked += 360
	} else if diffLocked > 180 {
		diffLocked -= 360
	}
	if diffLocked > 0.5 || diffLocked < -0.5 {
		t.Fatalf("expected locked turret aim_direction (%.2f) to match direction (%.2f)", cLocked.AimDirection, cLocked.Direction)
	}

	// Unlock turret and point it 120 degrees away from current heading
	unlocked := false
	zero := 0.0
	customDir := cLocked.Direction + 120.0
	if customDir >= 360.0 {
		customDir -= 360.0
	}
	elev := 35.0
	rawUnlock, _ := json.Marshal(player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &zero,
		RightWheelForce: &zero,
		TurretLocked:    &unlocked,
		AimDirection:    &customDir,
		AimElevation:    &elev,
	})
	unlockRec := httptest.NewRecorder()
	handler.ServeHTTP(unlockRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawUnlock)))
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("unlock input status=%d", unlockRec.Code)
	}

	time.Sleep(220 * time.Millisecond)

	cUnlocked, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found after unlock")
	}
	if cUnlocked.TurretLocked {
		t.Fatalf("expected turret_locked=false after unlock")
	}
	diffUnlocked := cUnlocked.AimDirection - customDir
	if diffUnlocked < -180 {
		diffUnlocked += 360
	} else if diffUnlocked > 180 {
		diffUnlocked -= 360
	}
	if diffUnlocked > 2.0 || diffUnlocked < -2.0 {
		t.Fatalf("expected unlocked aim_direction near %.2f, got %.2f (hull %.2f)", customDir, cUnlocked.AimDirection, cUnlocked.Direction)
	}

	// Re-lock turret; aim_direction should snap back to chassis direction
	relocked := true
	rawRelock, _ := json.Marshal(player.InputPayload{
		PlayerID:     spawnResp.PlayerID,
		TurretLocked: &relocked,
	})
	relockRec := httptest.NewRecorder()
	handler.ServeHTTP(relockRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawRelock)))
	if relockRec.Code != http.StatusOK {
		t.Fatalf("relock input status=%d", relockRec.Code)
	}

	time.Sleep(120 * time.Millisecond)

	cRelocked, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found after relock")
	}
	if !cRelocked.TurretLocked {
		t.Fatalf("expected turret_locked=true after relock")
	}
	diffRelocked := cRelocked.AimDirection - cRelocked.Direction
	if diffRelocked < -180 {
		diffRelocked += 360
	} else if diffRelocked > 180 {
		diffRelocked -= 360
	}
	if diffRelocked > 0.5 || diffRelocked < -0.5 {
		t.Fatalf("expected relocked aim_direction (%.2f) to match direction (%.2f)", cRelocked.AimDirection, cRelocked.Direction)
	}
}
