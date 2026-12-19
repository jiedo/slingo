package player

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"slingo/core"
	"slingo/ui"
)

// PlayerInfo describes a registered human-controlled catapult.
type PlayerInfo struct {
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
}

// Manager coordinates human-controlled catapults across match lifecycles and HTTP APIs.
type Manager struct {
	mu           sync.RWMutex
	nextID       int
	players      map[string]*HumanBot
	order        []string
	activeGround *core.Ground
	onAutoStart  func(name string) (*HumanBot, error)
}

func NewManager() *Manager {
	return &Manager{
		players: make(map[string]*HumanBot),
	}
}

// SetAutoStartHook configures an optional callback invoked when a user tries to spawn
// while no match is currently running (e.g. idle or finished).
func (m *Manager) SetAutoStartHook(fn func(name string) (*HumanBot, error)) {
	m.mu.Lock()
	m.onAutoStart = fn
	m.mu.Unlock()
}

// Reset stops all human bots and clears state for a new match.
func (m *Manager) Reset() {
	m.mu.Lock()
	old := make([]*HumanBot, 0, len(m.players))
	for _, p := range m.players {
		old = append(old, p)
	}
	m.players = make(map[string]*HumanBot)
	m.order = m.order[:0]
	m.activeGround = nil
	m.mu.Unlock()

	for _, p := range old {
		if p != nil {
			p.Stop()
		}
	}
}

// AttachGround binds the currently running Ground so mid-match spawns can be enqueued.
func (m *Manager) AttachGround(g *core.Ground) {
	m.mu.Lock()
	m.activeGround = g
	m.mu.Unlock()
}

// DetachGround unbinds the Ground when a match ends.
func (m *Manager) DetachGround(g *core.Ground) {
	m.mu.Lock()
	if m.activeGround == g {
		m.activeGround = nil
	}
	m.mu.Unlock()
}

// CreateInitialPlayer creates and registers a HumanBot before match start.
func (m *Manager) CreateInitialPlayer(name string) *HumanBot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.createLocked(name)
}

func (m *Manager) createLocked(name string) *HumanBot {
	m.nextID++
	id := fmt.Sprintf("human-%d", m.nextID)
	clean := strings.TrimSpace(name)
	if clean == "" {
		clean = fmt.Sprintf("Player-%d", m.nextID)
	}
	bot := NewHumanBot(id, clean)
	m.players[id] = bot
	m.order = append(m.order, id)
	return bot
}

// SpawnPlayer dynamically adds a human-controlled catapult into the running match.
func (m *Manager) SpawnPlayer(ctx context.Context, name string, pos *ui.Vector) (*HumanBot, error) {
	m.mu.Lock()
	g := m.activeGround
	autoStart := m.onAutoStart
	m.mu.Unlock()

	if g == nil {
		if autoStart != nil {
			return autoStart(name)
		}
		return nil, errors.New("no active match running")
	}

	m.mu.Lock()
	bot := m.createLocked(name)
	m.mu.Unlock()

	if _, err := g.EnqueueSpawn(ctx, bot, "human", bot.ID(), pos); err != nil {
		m.RemovePlayer(bot.ID())
		return nil, err
	}
	return bot, nil
}

// Get returns a registered HumanBot by player_id.
func (m *Manager) Get(playerID string) (*HumanBot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.players[playerID]
	return b, ok
}

// RemovePlayer stops and removes a player controller.
func (m *Manager) RemovePlayer(playerID string) bool {
	m.mu.Lock()
	bot, ok := m.players[playerID]
	if ok {
		delete(m.players, playerID)
	}
	m.mu.Unlock()
	if ok && bot != nil {
		zero := 0.0
		bot.ApplyInput(InputPayload{
			PlayerID:        playerID,
			LeftWheelForce:  &zero,
			RightWheelForce: &zero,
		})
		bot.Stop()
	}
	return ok
}

// List returns metadata for all registered players in the current match.
func (m *Manager) List() []PlayerInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]PlayerInfo, 0, len(m.players))
	for _, id := range m.order {
		if b, ok := m.players[id]; ok {
			res = append(res, PlayerInfo{
				PlayerID: b.ID(),
				Name:     b.GetName(),
				Active:   !b.IsStopped(),
			})
		}
	}
	return res
}

// RegisterRoutes attaches player control HTTP endpoints.
func (m *Manager) RegisterRoutes(register func(pattern string, handler http.HandlerFunc)) {
	register("/api/player/spawn", m.handleSpawn)
	register("/api/player/input", m.handleInput)
	register("/api/player/remove", m.handleRemove)
	register("/api/player/list", m.handleList)
}

type spawnHTTPRequest struct {
	Name string `json:"name"`
	Pos  *struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	} `json:"pos,omitempty"`
}

func (m *Manager) handleSpawn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req spawnHTTPRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
	}
	var pos *ui.Vector
	if req.Pos != nil {
		pos = &ui.Vector{X: req.Pos.X, Y: req.Pos.Y}
	}
	bot, err := m.SpawnPlayer(r.Context(), req.Name, pos)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"player_id": bot.ID(),
		"name":      bot.GetName(),
	})
}

func (m *Manager) handleInput(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var payload InputPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	bot, ok := m.Get(payload.PlayerID)
	if !ok || bot.IsStopped() {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "unknown or inactive player_id"})
		return
	}
	if payload.TurretLocked != nil {
		m.mu.RLock()
		g := m.activeGround
		m.mu.RUnlock()
		if g != nil {
			g.SetPlayerTurretLocked(payload.PlayerID, *payload.TurretLocked)
		}
	}
	bot.ApplyInput(payload)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (m *Manager) handleRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST required"})
		return
	}
	var req struct {
		PlayerID string `json:"player_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	removed := m.RemovePlayer(req.PlayerID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": removed})
}

func (m *Manager) handleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET required"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"players": m.List(),
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
