package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	State      string       `json:"state"` // idle, waiting_remote, running, finished, stopped
	Config     MatchConfig  `json:"config"`
	RecordPath string       `json:"record_path,omitempty"`
	LastResult *MatchResult `json:"last_result,omitempty"`
}

// StartRequest allows partial overrides of the default MatchConfig via HTTP.
type StartRequest struct {
	Seed          *int64   `json:"seed,omitempty"`
	Terrain       *string  `json:"terrain,omitempty"`
	Wind          *bool    `json:"wind,omitempty"`
	Bots          []string `json:"bots,omitempty"`
	HumanPlayers  []string `json:"human_players,omitempty"`
	RemoteBots    *int     `json:"remote_bots,omitempty"`
	TickMs        *int     `json:"tick_ms,omitempty"`
	MaxTicks      *int     `json:"max_ticks,omitempty"`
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
	defaultCfg     MatchConfig
	activeCfg      MatchConfig
	matchID        int
	state          string
	recordBasePath string
	recordPath     string
	lastResult     *MatchResult

	cancel context.CancelFunc
	doneCh chan struct{}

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
	pm.SetAutoStartHook(sm.autoStartWithHumanPlayer)
	return sm
}

// PlayerManager returns the session's human player manager.
func (m *SessionManager) PlayerManager() *player.Manager {
	return m.playerMgr
}

func (m *SessionManager) autoStartWithHumanPlayer(name string) (*player.HumanBot, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		clean = "Player-1"
	}
	if _, err := m.StartMatch(StartRequest{
		HumanPlayers: []string{clean},
	}); err != nil {
		return nil, err
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		for _, info := range m.playerMgr.List() {
			if info.Active {
				if bot, ok := m.playerMgr.Get(info.PlayerID); ok {
					return bot, nil
				}
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	return nil, errors.New("timed out waiting for player spawn after auto-start")
}

// StartMatch cancels any running match, resets hub & remote state, and starts a new match.
func (m *SessionManager) StartMatch(req StartRequest) (MatchStatus, error) {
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
	m.cancel = cancel
	m.doneCh = doneCh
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

		res, runErr := RunMatchWithPlayers(ctx, normalized, m.remoteMgr, m.playerMgr, onFrame, onState)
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
	return m.statusLocked()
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
	var resCopy *MatchResult
	if m.lastResult != nil {
		r := *m.lastResult
		resCopy = &r
	}
	return MatchStatus{
		MatchID:    m.matchID,
		State:      m.state,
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
	out.HumanPlayers = append([]string(nil), base.HumanPlayers...)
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

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
