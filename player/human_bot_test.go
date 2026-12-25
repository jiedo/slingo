package player_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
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

	// Spawn a human player; turret should be unlocked by default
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

	time.Sleep(120 * time.Millisecond)

	cDefault, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found in snapshots")
	}
	if cDefault.TurretLocked {
		t.Fatalf("expected human player to have turret_locked=false by default")
	}

	// Point turret 120 degrees away from current heading without unlocking first
	zero := 0.0
	customDir := cDefault.Direction + 120.0
	if customDir >= 360.0 {
		customDir -= 360.0
	}
	elev := 35.0
	rawAim, _ := json.Marshal(player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &zero,
		RightWheelForce: &zero,
		AimDirection:    &customDir,
		AimElevation:    &elev,
	})
	aimRec := httptest.NewRecorder()
	handler.ServeHTTP(aimRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawAim)))
	if aimRec.Code != http.StatusOK {
		t.Fatalf("aim input status=%d", aimRec.Code)
	}

	time.Sleep(220 * time.Millisecond)

	cAimed, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found after free aim")
	}
	if cAimed.TurretLocked {
		t.Fatalf("expected turret_locked=false during default free aim")
	}
	diffUnlocked := cAimed.AimDirection - customDir
	if diffUnlocked < -180 {
		diffUnlocked += 360
	} else if diffUnlocked > 180 {
		diffUnlocked -= 360
	}
	if diffUnlocked > 2.0 || diffUnlocked < -2.0 {
		t.Fatalf("expected default unlocked aim_direction near %.2f, got %.2f (hull %.2f)", customDir, cAimed.AimDirection, cAimed.Direction)
	}

	// Lock turret and turn in place with differential wheel forces; aim_direction should track heading
	locked := true
	lf := 180.0
	rf := -180.0
	rawLock, _ := json.Marshal(player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &lf,
		RightWheelForce: &rf,
		TurretLocked:    &locked,
	})
	lockRec := httptest.NewRecorder()
	handler.ServeHTTP(lockRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawLock)))
	if lockRec.Code != http.StatusOK {
		t.Fatalf("lock input status=%d", lockRec.Code)
	}

	time.Sleep(220 * time.Millisecond)

	cLocked, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found after lock")
	}
	if !cLocked.TurretLocked {
		t.Fatalf("expected turret_locked=true after lock")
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

	// Unlock turret again and verify turret_locked returns to false
	unlocked := false
	rawUnlock, _ := json.Marshal(player.InputPayload{
		PlayerID:        spawnResp.PlayerID,
		LeftWheelForce:  &zero,
		RightWheelForce: &zero,
		TurretLocked:    &unlocked,
	})
	unlockRec := httptest.NewRecorder()
	handler.ServeHTTP(unlockRec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(rawUnlock)))
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("unlock input status=%d", unlockRec.Code)
	}

	time.Sleep(120 * time.Millisecond)

	cUnlocked, ok := getLatestPlayer()
	if !ok {
		t.Fatalf("LockTester not found after unlock")
	}
	if cUnlocked.TurretLocked {
		t.Fatalf("expected turret_locked=false after unlock")
	}
}

func TestMultiBrowserIndependentControlLeaveAndRematch(t *testing.T) {
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	bunkersZero := 0
	defCfg := engine.MatchConfig{
		Terrain:     "flat",
		Wind:        false,
		Bots:        []string{"sniper", "brawler"},
		Bunkers:     &bunkersZero,
		TickMs:      15,
		MaxTicks:    800,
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

	type spawnRespDTO struct {
		OK       bool   `json:"ok"`
		PlayerID string `json:"player_id"`
		ClientID string `json:"client_id"`
		Name     string `json:"name"`
	}

	spawnForBrowser := func(clientID, name string, x, y float64) spawnRespDTO {
		t.Helper()
		payload := map[string]any{
			"client_id": clientID,
			"name":      name,
			"pos":       map[string]float64{"x": x, "y": y},
		}
		raw, _ := json.Marshal(payload)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/player/spawn", bytes.NewReader(raw)))
		if rec.Code != http.StatusOK {
			t.Fatalf("spawn(%s) failed: status=%d body=%s", clientID, rec.Code, rec.Body.String())
		}
		var out spawnRespDTO
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal spawn(%s): %v", clientID, err)
		}
		return out
	}

	// Browser A and Browser B join the same match with default empty names; Browser C collides with AI "sniper"
	respA := spawnForBrowser("browser-A", "", -60, 0)
	respB := spawnForBrowser("browser-B", "", 60, 0)
	respC := spawnForBrowser("browser-C", "sniper", 0, 60)

	if respA.PlayerID == respB.PlayerID || respA.PlayerID == respC.PlayerID {
		t.Fatalf("expected distinct player_ids across browsers: A=%+v B=%+v C=%+v", respA, respB, respC)
	}
	if respA.Name != "Player-1" || respB.Name != "Player-2" {
		t.Fatalf("expected auto-assigned Player-1 & Player-2, got A=%q B=%q", respA.Name, respB.Name)
	}
	if respC.Name != "sniper-2" {
		t.Fatalf("expected AI-colliding name 'sniper' to become 'sniper-2', got %q", respC.Name)
	}

	// Re-spawning from Browser A while still alive should idempotently return Browser A's existing tank
	respAAgain := spawnForBrowser("browser-A", "", -60, 0)
	if respAAgain.PlayerID != respA.PlayerID {
		t.Fatalf("expected idempotent re-attach for alive browser-A, got %s vs %s", respAAgain.PlayerID, respA.PlayerID)
	}

	// Verify GET /api/player/me isolates each browser's identity and returns found=false for spectators
	checkMe := func(clientID string) (bool, player.PlayerInfo) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/player/me?client_id="+clientID, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/player/me status=%d", rec.Code)
		}
		var out struct {
			OK     bool              `json:"ok"`
			Found  bool              `json:"found"`
			Player player.PlayerInfo `json:"player"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal /api/player/me: %v", err)
		}
		return out.Found, out.Player
	}

	if found, info := checkMe("browser-A"); !found || info.PlayerID != respA.PlayerID || !info.Alive {
		t.Fatalf("unexpected /api/player/me for browser-A: found=%v info=%+v", found, info)
	}
	if found, info := checkMe("browser-B"); !found || info.PlayerID != respB.PlayerID || !info.Alive {
		t.Fatalf("unexpected /api/player/me for browser-B: found=%v info=%+v", found, info)
	}
	if found, _ := checkMe("spectator-tab"); found {
		t.Fatalf("expected spectator-tab to have found=false")
	}

	// Send independent controls from Browser A (aim 30 deg, forward 190) and Browser B (aim 215 deg, reverse -170)
	sendInput := func(pid string, lf, rf, aim float64) {
		raw, _ := json.Marshal(player.InputPayload{
			PlayerID:        pid,
			LeftWheelForce:  &lf,
			RightWheelForce: &rf,
			AimDirection:    &aim,
		})
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/player/input", bytes.NewReader(raw)))
		if rec.Code != http.StatusOK {
			t.Fatalf("input(%s) status=%d body=%s", pid, rec.Code, rec.Body.String())
		}
	}
	sendInput(respA.PlayerID, 190, 190, 30)
	sendInput(respB.PlayerID, -170, -170, 215)

	time.Sleep(180 * time.Millisecond)

	getLatestFrame := func() core.FrameSnapshot {
		repRec := httptest.NewRecorder()
		handler.ServeHTTP(repRec, httptest.NewRequest(http.MethodGet, "/api/replay", nil))
		lines := bytes.Split(bytes.TrimSpace(repRec.Body.Bytes()), []byte("\n"))
		var snap core.FrameSnapshot
		for i := len(lines) - 1; i >= 0; i-- {
			if len(lines[i]) == 0 {
				continue
			}
			if err := json.Unmarshal(lines[i], &snap); err == nil {
				return snap
			}
		}
		t.Fatalf("no valid frame snapshot in /api/replay")
		return snap
	}

	snap1 := getLatestFrame()
	var cataA, cataB *core.CatapultSnapshot
	for i := range snap1.Catapults {
		c := &snap1.Catapults[i]
		if c.PlayerID == respA.PlayerID {
			cataA = c
		} else if c.PlayerID == respB.PlayerID {
			cataB = c
		}
	}
	if cataA == nil || cataB == nil {
		t.Fatalf("expected both browser catapults in snapshot, got A=%v B=%v", cataA, cataB)
	}
	if cataA.LeftWheelForce <= 100 || cataB.LeftWheelForce >= -100 {
		t.Fatalf("expected independent wheel forces (A>100, B<-100), got A=%.1f B=%.1f", cataA.LeftWheelForce, cataB.LeftWheelForce)
	}

	// Browser A clicks Leave (/api/player/remove): its catapult must retire (alive=false) while Browser B stays alive
	rmBody, _ := json.Marshal(map[string]string{
		"client_id": "browser-A",
		"player_id": respA.PlayerID,
	})
	rmRec := httptest.NewRecorder()
	handler.ServeHTTP(rmRec, httptest.NewRequest(http.MethodPost, "/api/player/remove", bytes.NewReader(rmBody)))
	if rmRec.Code != http.StatusOK {
		t.Fatalf("remove browser-A failed: status=%d", rmRec.Code)
	}

	time.Sleep(80 * time.Millisecond)
	snapAfterLeave := getLatestFrame()
	for _, c := range snapAfterLeave.Catapults {
		if c.PlayerID == respA.PlayerID && c.Alive {
			t.Fatalf("expected departed browser-A catapult to be retired (alive=false), got %+v", c)
		}
		if c.PlayerID == respB.PlayerID && !c.Alive {
			t.Fatalf("expected browser-B catapult to remain alive after browser-A left")
		}
	}

	// Trigger Rematch (POST /api/match/start with {}):
	// Active online seats (browser-B and browser-C) must automatically spawn in Match #2 and rebind to their client_ids,
	// whereas departed browser-A must NOT respawn.
	rematchRec := httptest.NewRecorder()
	handler.ServeHTTP(rematchRec, httptest.NewRequest(http.MethodPost, "/api/match/start", bytes.NewReader([]byte(`{}`))))
	if rematchRec.Code != http.StatusOK {
		t.Fatalf("rematch StartMatch failed: status=%d body=%s", rematchRec.Code, rematchRec.Body.String())
	}

	deadline := time.Now().Add(1500 * time.Millisecond)
	var newInfoB, newInfoC player.PlayerInfo
	var okB, okC bool
	for time.Now().Before(deadline) {
		okB, newInfoB = checkMe("browser-B")
		okC, newInfoC = checkMe("browser-C")
		if okB && okC && newInfoB.Alive && newInfoC.Alive {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !okB || !okC {
		t.Fatalf("expected browser-B and browser-C to auto-spawn in rematch: okB=%v (%+v) okC=%v (%+v)", okB, newInfoB, okC, newInfoC)
	}
	if okA, _ := checkMe("browser-A"); okA {
		t.Fatalf("expected departed browser-A NOT to respawn on rematch")
	}
	if newInfoB.Name != "Player-1" || newInfoC.Name != "sniper-2" {
		t.Fatalf("unexpected rematch player names: B=%q C=%q", newInfoB.Name, newInfoC.Name)
	}
}

func TestConcurrentMultiBrowserAutoStartJoinsSameMatch(t *testing.T) {
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(0)
	defCfg := engine.MatchConfig{
		Terrain:  "flat",
		Wind:     false,
		Bots:     []string{"sniper", "dodger"},
		TickMs:   15,
		MaxTicks: 400,
	}
	mgr := engine.NewSessionManager(defCfg, hub, remoteMgr, "")
	mgr.RegisterRoutes(hub.RegisterHandler)
	handler := hub.Handler()

	// Both browsers click Join simultaneously while server is idle
	var wg sync.WaitGroup
	codes := make([]int, 2)
	names := make([]string, 2)
	pids := make([]string, 2)

	for idx, cid := range []string{"lan-pc-1", "lan-pc-2"} {
		wg.Add(1)
		go func(i int, clientID string) {
			defer wg.Done()
			raw, _ := json.Marshal(map[string]string{"client_id": clientID})
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/player/spawn", bytes.NewReader(raw)))
			codes[i] = rec.Code
			var out struct {
				PlayerID string `json:"player_id"`
				Name     string `json:"name"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			pids[i] = out.PlayerID
			names[i] = out.Name
		}(idx, cid)
	}
	wg.Wait()
	defer mgr.StopMatch()

	if codes[0] != http.StatusOK || codes[1] != http.StatusOK {
		t.Fatalf("expected both concurrent spawns to succeed, got codes=%v", codes)
	}
	if pids[0] == "" || pids[1] == "" || pids[0] == pids[1] {
		t.Fatalf("expected two distinct player_ids, got %v", pids)
	}
	if names[0] == names[1] {
		t.Fatalf("expected disambiguated player names, got %v", names)
	}
	st := mgr.Status()
	if st.MatchID != 1 {
		t.Fatalf("expected concurrent spawns to share match_id=1 without restarting, got match_id=%d", st.MatchID)
	}
	if got := len(mgr.PlayerManager().List()); got != 2 {
		t.Fatalf("expected 2 active human players in shared match, got %d", got)
	}
}
