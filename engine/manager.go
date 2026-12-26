package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"slingo/ai/bots"
	"slingo/core"
	"slingo/glog"
	"slingo/player"
	"slingo/remote"
	"slingo/viz"
)

// BotSpecDTO exposes built-in bot metadata over HTTP JSON.
type BotSpecDTO struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// MatchStatus describes the current session state.
type MatchStatus struct {
	MatchID    int          `json:"match_id"`
	State      string       `json:"state"` // idle, waiting_remote, running, paused, finished, stopped
	Paused     bool         `json:"paused"`
	Config     MatchConfig  `json:"config"`
	RecordPath string       `json:"record_path,omitempty"`
	LastResult *MatchResult `json:"last_result,omitempty"`
}

// PauseRequest configures the desired pause state via POST /api/match/pause.
type PauseRequest struct {
	Paused *bool `json:"paused,omitempty"`
}

// PauseEventPayload is sent over SSE `event: pause` when match pause state changes.
type PauseEventPayload struct {
	MatchID int    `json:"match_id"`
	Paused  bool   `json:"paused"`
	State   string `json:"state"`
}

// StartRequest allows partial overrides of the default MatchConfig via HTTP.
type StartRequest struct {
	Seed              *int64   `json:"seed,omitempty"`
	Terrain           *string  `json:"terrain,omitempty"`
	Wind              *bool    `json:"wind,omitempty"`
	Bots              []string `json:"bots,omitempty"`
	HumanPlayers      []string `json:"human_players,omitempty"`
	ClientID          string   `json:"client_id,omitempty"`
	JoinHuman         *bool    `json:"join_human,omitempty"`
	HumanName         *string  `json:"human_name,omitempty"`
	KeepOtherHumans   *bool    `json:"keep_other_humans,omitempty"`
	RemoteBots        *int     `json:"remote_bots,omitempty"`
	TickMs            *int     `json:"tick_ms,omitempty"`
	MaxTicks          *int     `json:"max_ticks,omitempty"`
	EnergyRegen       *float64 `json:"energy_regen,omitempty"`
	EnergyPacks       *bool    `json:"energy_packs,omitempty"`
	EnergyPackAmount  *int     `json:"energy_pack_amount,omitempty"`
	EnergyPackRespawn *int     `json:"energy_pack_respawn,omitempty"`
	AmmoPacks         *bool    `json:"ammo_packs,omitempty"`
	AmmoPackRespawn   *int     `json:"ammo_pack_respawn,omitempty"`
	RepairEnabled     *bool    `json:"repair_enabled,omitempty"`
	RepairCost        *int     `json:"repair_cost,omitempty"`
	Bunkers           *int     `json:"bunkers,omitempty"`
}

// ResetEventPayload is sent over SSE `event: reset` when a new match begins.
type ResetEventPayload struct {
	MatchID int         `json:"match_id"`
	Config  MatchConfig `json:"config"`
}

// RecordPathForMatch formats a per-match recording filename (e.g. battle.jsonl -> battle_1.jsonl).
func RecordPathForMatch(base string, matchID int) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return ""
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return fmt.Sprintf("%s_%d%s", stem, matchID, ext)
}

// SessionManager manages a single active match lifecycle in server mode.
type SessionManager struct {
	mu             sync.Mutex
	autoStartMu    sync.Mutex
	defaultCfg     MatchConfig
	activeCfg      MatchConfig
	matchID        int
	state          string
	recordBasePath string
	recordPath     string
	lastResult     *MatchResult

	cancel    context.CancelFunc
	doneCh    chan struct{}
	pauseCtrl *PauseController

	hub       *viz.Hub
	remoteMgr *remote.Manager
	playerMgr *player.Manager
}

func NewSessionManager(defaultCfg MatchConfig, hub *viz.Hub, remoteMgr *remote.Manager, recordBasePath string) *SessionManager {
	pm := player.NewManager()
	sm := &SessionManager{
		defaultCfg:     defaultCfg,
		activeCfg:      defaultCfg,
		state:          "idle",
		recordBasePath: strings.TrimSpace(recordBasePath),
		hub:            hub,
		remoteMgr:      remoteMgr,
		playerMgr:      pm,
	}
	pm.SetAutoStartClientHook(sm.autoStartWithHumanPlayer)
	return sm
}

// PlayerManager returns the session's human player manager.
func (m *SessionManager) PlayerManager() *player.Manager {
	return m.playerMgr
}

func (m *SessionManager) autoStartWithHumanPlayer(clientID, name string) (*player.HumanBot, error) {
	m.autoStartMu.Lock()
	defer m.autoStartMu.Unlock()

	cleanCID := strings.TrimSpace(clientID)
	cleanName := strings.TrimSpace(name)

	// If another concurrent browser request already started the match while we waited for autoStartMu,
	// join that running match directly instead of restarting it.
	if m.playerMgr.ActiveGround() != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		return m.playerMgr.SpawnPlayerForClient(ctx, cleanCID, cleanName, nil)
	}

	var req StartRequest
	if cleanCID != "" {
		join := true
		req = StartRequest{
			ClientID:  cleanCID,
			JoinHuman: &join,
			HumanName: &cleanName,
		}
	} else {
		if cleanName == "" {
			cleanName = "Player-1"
		}
		req = StartRequest{
			HumanPlayers: []string{cleanName},
		}
	}

	if _, err := m.StartMatch(req); err != nil {
		return nil, err
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if m.playerMgr.ActiveGround() != nil {
			if cleanCID != "" {
				if bot, _, ok := m.playerMgr.GetByClientID(cleanCID); ok && !bot.IsStopped() {
					return bot, nil
				}
			} else {
				for _, info := range m.playerMgr.List() {
					if info.Active {
						if bot, ok := m.playerMgr.Get(info.PlayerID); ok {
							return bot, nil
						}
					}
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	return nil, errors.New("timed out waiting for player spawn after auto-start")
}

// StartMatch cancels any running match, resets hub & remote state, and starts a new match.
func (m *SessionManager) StartMatch(req StartRequest) (MatchStatus, error) {
	if m.playerMgr != nil && req.ClientID != "" && req.JoinHuman != nil {
		m.playerMgr.UpdateSeatForMatchStart(req.ClientID, req.JoinHuman, req.HumanName)
	}

	m.mu.Lock()
	cfg := m.mergeConfigLocked(req)
	m.mu.Unlock()

	// Validate before stopping the existing match so invalid requests don't disrupt it.
	normalized, err := cfg.Normalize()
	if err != nil {
		return MatchStatus{}, err
	}

	// Stop any currently running match and wait for clean teardown.
	m.StopMatch()

	m.mu.Lock()
	m.matchID++
	matchID := m.matchID
	m.activeCfg = normalized
	m.lastResult = nil
	m.recordPath = RecordPathForMatch(m.recordBasePath, matchID)

	var recorder *viz.Recorder
	if m.recordPath != "" {
		rec, err := viz.NewRecorder(m.recordPath)
		if err != nil {
			m.mu.Unlock()
			return MatchStatus{}, fmt.Errorf("failed to create recorder %s: %w", m.recordPath, err)
		}
		recorder = rec
		glog.Infof("match #%d recording frames to %s", matchID, m.recordPath)
	}

	if m.remoteMgr != nil {
		m.remoteMgr.Reset(normalized.RemoteBots)
	}
	if m.playerMgr != nil {
		m.playerMgr.Reset()
	}
	if m.hub != nil {
		m.hub.Reset(ResetEventPayload{
			MatchID: matchID,
			Config:  normalized,
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	doneCh := make(chan struct{})
	pauseCtrl := NewPauseController()
	m.cancel = cancel
	m.doneCh = doneCh
	m.pauseCtrl = pauseCtrl
	if normalized.RemoteBots > 0 {
		m.state = "waiting_remote"
	} else {
		m.state = "running"
	}
	status := m.statusLocked()
	m.mu.Unlock()

	go func() {
		defer close(doneCh)
		if recorder != nil {
			defer func() {
				if err := recorder.Close(); err != nil {
					glog.Errorf("match #%d failed to close recorder: %v", matchID, err)
				}
			}()
		}

		onFrame := func(snap core.FrameSnapshot) {
			if recorder != nil {
				if err := recorder.Write(snap); err != nil {
					glog.Errorf("match #%d failed to write frame snapshot: %v", matchID, err)
				}
			}
			if m.hub != nil {
				m.hub.Publish(snap)
			}
		}

		onState := func(st string) {
			m.mu.Lock()
			if m.matchID == matchID {
				m.state = st
			}
			m.mu.Unlock()
		}

		res, runErr := RunMatchWithControl(ctx, normalized, m.remoteMgr, m.playerMgr, pauseCtrl, onFrame, onState)
		res.MatchID = matchID
		if runErr != nil {
			glog.Errorf("match #%d error: %v", matchID, runErr)
		} else if res.Cancelled {
			glog.Infof("match #%d stopped/cancelled at tick %d.", matchID, res.Ticks)
		} else {
			glog.Infof("match #%d finished!\n%s", matchID, res.Summary)
		}

		m.mu.Lock()
		if m.matchID == matchID {
			resCopy := res
			m.lastResult = &resCopy
			if res.Cancelled {
				m.state = "stopped"
			} else {
				m.state = "finished"
			}
		}
		m.mu.Unlock()
	}()

	return status, nil
}

// StopMatch gracefully cancels the currently active match and waits for it to stop.
func (m *SessionManager) StopMatch() MatchStatus {
	m.mu.Lock()
	cancel := m.cancel
	doneCh := m.doneCh
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if doneCh != nil {
		<-doneCh
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancel = nil
	m.doneCh = nil
	m.pauseCtrl = nil
	return m.statusLocked()
}

// SetPaused pauses or resumes the currently active match.
func (m *SessionManager) SetPaused(paused bool) (MatchStatus, error) {
	m.mu.Lock()
	if m.pauseCtrl == nil || (m.state != "running" && m.state != "paused") {
		m.mu.Unlock()
		return MatchStatus{}, errors.New("no active match to pause or resume")
	}
	m.pauseCtrl.SetPaused(paused)
	if paused {
		m.state = "paused"
	} else {
		m.state = "running"
	}
	payload := PauseEventPayload{
		MatchID: m.matchID,
		Paused:  paused,
		State:   m.state,
	}
	st := m.statusLocked()
	hub := m.hub
	m.mu.Unlock()

	if hub != nil {
		hub.PublishPause(payload)
	}
	if paused {
		glog.Infof("match #%d paused.", payload.MatchID)
	} else {
		glog.Infof("match #%d resumed.", payload.MatchID)
	}
	return st, nil
}

// TogglePause flips the pause state of the currently active match.
func (m *SessionManager) TogglePause() (MatchStatus, error) {
	m.mu.Lock()
	if m.pauseCtrl == nil || (m.state != "running" && m.state != "paused") {
		m.mu.Unlock()
		return MatchStatus{}, errors.New("no active match to pause or resume")
	}
	nextPaused := m.state != "paused"
	m.mu.Unlock()
	return m.SetPaused(nextPaused)
}

// PauseMatch pauses the currently running match.
func (m *SessionManager) PauseMatch() (MatchStatus, error) {
	return m.SetPaused(true)
}

// ResumeMatch resumes the currently paused match.
func (m *SessionManager) ResumeMatch() (MatchStatus, error) {
	return m.SetPaused(false)
}

// Status returns a thread-safe snapshot of the current session status.
func (m *SessionManager) Status() MatchStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked()
}

func (m *SessionManager) statusLocked() MatchStatus {
	cfgCopy := m.activeCfg
	cfgCopy.Bots = append([]string(nil), m.activeCfg.Bots...)
	cfgCopy.HumanPlayers = append([]string(nil), m.activeCfg.HumanPlayers...)
	cfgCopy.HumanSeats = append([]HumanPlayerSeat(nil), m.activeCfg.HumanSeats...)
	var resCopy *MatchResult
	if m.lastResult != nil {
		r := *m.lastResult
		resCopy = &r
	}
	return MatchStatus{
		MatchID:    m.matchID,
		State:      m.state,
		Paused:     m.state == "paused",
		Config:     cfgCopy,
		RecordPath: m.recordPath,
		LastResult: resCopy,
	}
}

func (m *SessionManager) mergeConfigLocked(req StartRequest) MatchConfig {
	base := m.activeCfg
	if len(base.Bots) == 0 && base.RemoteBots == 0 {
		base = m.defaultCfg
	}
	out := base
	out.Bots = append([]string(nil), base.Bots...)
	out.HumanPlayers = nil
	out.HumanSeats = nil
	// Default to a fresh random seed on each new match unless explicitly specified.
	out.Seed = 0

	if req.Seed != nil {
		out.Seed = *req.Seed
	}
	if req.Terrain != nil {
		out.Terrain = *req.Terrain
	}
	if req.Wind != nil {
		out.Wind = *req.Wind
	}
	if req.Bots != nil {
		out.Bots = append([]string(nil), req.Bots...)
	}

	if req.HumanPlayers != nil {
		out.HumanPlayers = append([]string(nil), req.HumanPlayers...)
		if strings.TrimSpace(req.ClientID) != "" && len(req.HumanPlayers) == 1 {
			out.HumanSeats = []HumanPlayerSeat{{
				ClientID: strings.TrimSpace(req.ClientID),
				Name:     req.HumanPlayers[0],
			}}
		}
	} else {
		keepOthers := req.KeepOtherHumans == nil || *req.KeepOtherHumans
		var seats []player.SeatSpec
		if m.playerMgr != nil {
			if keepOthers {
				seats = m.playerMgr.ActiveSeats("")
			} else if strings.TrimSpace(req.ClientID) != "" {
				seats = m.playerMgr.ActiveSeats(req.ClientID)
			}
		}
		if len(seats) > 0 {
			out.HumanSeats = make([]HumanPlayerSeat, 0, len(seats))
			for _, s := range seats {
				out.HumanSeats = append(out.HumanSeats, HumanPlayerSeat{
					ClientID: s.ClientID,
					Name:     s.Name,
				})
			}
		} else if req.JoinHuman == nil && strings.TrimSpace(req.ClientID) == "" {
			// Legacy/CLI rematch without client_id: preserve configured non-client human players if any.
			for _, s := range base.HumanSeats {
				if s.ClientID == "" && s.Name != "" {
					out.HumanSeats = append(out.HumanSeats, s)
				}
			}
			if len(out.HumanSeats) == 0 && len(base.HumanPlayers) > 0 {
				hasOnlyLegacy := len(base.HumanSeats) == 0
				if hasOnlyLegacy {
					out.HumanPlayers = append([]string(nil), base.HumanPlayers...)
				}
			}
		}
	}

	if req.RemoteBots != nil {
		out.RemoteBots = *req.RemoteBots
	}
	if req.TickMs != nil {
		out.TickMs = *req.TickMs
	}
	if req.MaxTicks != nil {
		out.MaxTicks = *req.MaxTicks
	}
	if req.EnergyRegen != nil {
		out.EnergyRegen = *req.EnergyRegen
	}
	if req.EnergyPacks != nil {
		v := *req.EnergyPacks
		out.EnergyPacks = &v
	}
	if req.EnergyPackAmount != nil {
		out.EnergyPackAmount = *req.EnergyPackAmount
	}
	if req.EnergyPackRespawn != nil {
		out.EnergyPackRespawn = *req.EnergyPackRespawn
	}
	if req.AmmoPacks != nil {
		v := *req.AmmoPacks
		out.AmmoPacks = &v
	}
	if req.AmmoPackRespawn != nil {
		out.AmmoPackRespawn = *req.AmmoPackRespawn
	}
	if req.RepairEnabled != nil {
		out.RepairEnabled = *req.RepairEnabled
	}
	if req.RepairCost != nil {
		out.RepairCost = *req.RepairCost
	}
	if req.Bunkers != nil {
		v := *req.Bunkers
		out.Bunkers = &v
	}
	return out
}

// RegisterRoutes attaches match control and player control endpoints to the HTTP server.
func (m *SessionManager) RegisterRoutes(register func(pattern string, handler http.HandlerFunc)) {
	register("/api/meta", m.handleMeta)
	register("/api/match/start", m.handleStart)
	register("/api/match/stop", m.handleStop)
	register("/api/match/pause", m.handlePause)
	register("/api/match/resume", m.handleResume)
	register("/api/bunker/deploy", m.handleBunkerDeploy)
	register("/api/bunker/repair", m.handleBunkerRepair)
	if m.playerMgr != nil {
		m.playerMgr.RegisterRoutes(register)
	}
}

func (m *SessionManager) handleMeta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET required"})
		return
	}
	specs := bots.ListSpecs()
	botList := make([]BotSpecDTO, 0, len(specs))
	for _, s := range specs {
		botList = append(botList, BotSpecDTO{Name: s.Name, Description: s.Description})
	}
	m.mu.Lock()
	defCfg := m.defaultCfg
	defCfg.Bots = append([]string(nil), m.defaultCfg.Bots...)
	st := m.statusLocked()
	m.mu.Unlock()

	var players []player.PlayerInfo
	if m.playerMgr != nil {
		players = m.playerMgr.List()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"bots":           botList,
		"default_config": defCfg,
		"status":         st,
		"players":        players,
	})
}

func (m *SessionManager) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req StartRequest
	if r.Body != nil {
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
	}

	status, err := m.StartMatch(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": status,
	})
}

func (m *SessionManager) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	status := m.StopMatch()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": status,
	})
}

func (m *SessionManager) handlePause(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req PauseRequest
	if r.Body != nil {
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
	}
	var (
		status MatchStatus
		err    error
	)
	if req.Paused != nil {
		status, err = m.SetPaused(*req.Paused)
	} else {
		status, err = m.TogglePause()
	}
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": status,
	})
}

func (m *SessionManager) handleResume(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	status, err := m.ResumeMatch()
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"status": status,
	})
}

var alliedBotStrategies = []struct {
	kind  string
	label string
}{
	{kind: "brawler", label: "突击"},
	{kind: "sniper", label: "狙击"},
	{kind: "dodger", label: "游侠"},
	{kind: "interceptor", label: "防空"},
	{kind: "scavenger", label: "续航"},
	{kind: "survivor", label: "收割"},
}

var alliedCallsigns = []string{
	"铁拳", "苍鹰", "雷霆", "猎豹", "战狼", "赤焰", "幽灵", "重锤", "疾风", "狂狮",
}

func (m *SessionManager) handleBunkerDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req struct {
		PlayerID string `json:"player_id"`
		BunkerID int    `json:"bunker_id,omitempty"`
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
	}
	pid := strings.TrimSpace(req.PlayerID)
	if pid == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "player_id required"})
		return
	}
	if m.playerMgr == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "player manager unavailable"})
		return
	}
	g := m.playerMgr.ActiveGround()
	if g == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "no active match running"})
		return
	}
	pos, ownerName, alive := g.PlayerPosition(pid)
	if !alive {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "你的战车未存活，无法操作地堡"})
		return
	}

	var targetBunker *core.Bunker
	if req.BunkerID > 0 {
		targetBunker = g.BunkerByID(req.BunkerID)
	} else {
		bestDist := math.Inf(1)
		for _, b := range g.Bunkers() {
			if b == nil || b.Destroyed || !b.Captured || !b.IsAlliedWithPlayer(pid) {
				continue
			}
			d := math.Hypot(pos.X-b.Center.X, pos.Y-b.Center.Y)
			if d < bestDist {
				bestDist = d
				targetBunker = b
			}
		}
	}

	if targetBunker == nil || targetBunker.Destroyed || !targetBunker.Captured || !targetBunker.IsAlliedWithPlayer(pid) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "尚未占领该地堡"})
		return
	}

	dist := math.Hypot(pos.X-targetBunker.Center.X, pos.Y-targetBunker.Center.Y)
	if dist > core.BunkerDeployRadius+4.0 {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "请靠近地堡核心再操作战车释放台"})
		return
	}

	if targetBunker.DeployCooldownRemain > 0 {
		sec := float64(targetBunker.DeployCooldownRemain) * core.TickDT
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("地堡正在修补战车，还需 %.1f 秒", sec),
		})
		return
	}

	aliveAllies := g.CountAliveAlliesForBunker(targetBunker.ID)
	if aliveAllies >= core.BunkerMaxAlliesPerBunker {
		writeJSON(w, http.StatusConflict, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("该地堡友军战车已达上限 (%d/%d)", aliveAllies, core.BunkerMaxAlliesPerBunker),
		})
		return
	}

	// Pick a random combat bot strategy and a unique callsign
	strat := alliedBotStrategies[rand.Intn(len(alliedBotStrategies))]
	callsign := alliedCallsigns[rand.Intn(len(alliedCallsigns))]
	taken := make(map[string]bool)
	for _, n := range g.CatapultNames() {
		taken[strings.ToLower(n)] = true
	}
	baseName := fmt.Sprintf("%s·%s", callsign, strat.label)
	uniqueName := player.AllocateUniqueName(baseName, taken)

	bot, err := bots.NewByKind(strat.kind, uniqueName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if _, err := g.EnqueueAlliedSpawn(ctx, bot, ownerName, pid, targetBunker.ID); err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}

	glog.Infof("bunker %s deployed allied %s (%s) for %s", targetBunker.Name, uniqueName, strat.kind, ownerName)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"bunker_id":    targetBunker.ID,
		"bunker_name":  targetBunker.Name,
		"name":         uniqueName,
		"strategy":     strat.kind,
		"alive_allies": aliveAllies + 1,
		"max_allies":   core.BunkerMaxAlliesPerBunker,
	})
}

func (m *SessionManager) handleBunkerRepair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req struct {
		PlayerID string `json:"player_id"`
		BunkerID int    `json:"bunker_id,omitempty"`
		Kind     string `json:"kind"` // "walls", "turrets", "core"
	}
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
	}
	pid := strings.TrimSpace(req.PlayerID)
	kind := strings.ToLower(strings.TrimSpace(req.Kind))
	if pid == "" || kind == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "player_id and kind required"})
		return
	}
	if m.playerMgr == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "player manager unavailable"})
		return
	}
	g := m.playerMgr.ActiveGround()
	if g == nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "no active match running"})
		return
	}
	pos, _, alive := g.PlayerPosition(pid)
	if !alive {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "你的战车未存活，无法操作地堡"})
		return
	}

	var targetBunker *core.Bunker
	if req.BunkerID > 0 {
		targetBunker = g.BunkerByID(req.BunkerID)
	} else {
		bestDist := math.Inf(1)
		for _, b := range g.Bunkers() {
			if b == nil || b.Destroyed || !b.Captured || !b.IsAlliedWithPlayer(pid) {
				continue
			}
			d := math.Hypot(pos.X-b.Center.X, pos.Y-b.Center.Y)
			if d < bestDist {
				bestDist = d
				targetBunker = b
			}
		}
	}
	if targetBunker == nil || targetBunker.Destroyed || !targetBunker.Captured || !targetBunker.IsAlliedWithPlayer(pid) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "尚未占领该地堡"})
		return
	}
	dist := math.Hypot(pos.X-targetBunker.Center.X, pos.Y-targetBunker.Center.Y)
	if dist > core.BunkerDeployRadius+4.0 {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "请靠近地堡核心再操作维修台"})
		return
	}

	repaired, msg, err := g.RepairBunker(targetBunker.ID, pid, kind)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"bunker_id":   targetBunker.ID,
		"bunker_name": targetBunker.Name,
		"kind":        kind,
		"repaired":    repaired,
		"message":     msg,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
