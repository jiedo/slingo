package player

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"slingo/core"
	"slingo/ui"
)

const seatIdleTTL = 30 * time.Minute

// PlayerInfo describes a registered human-controlled catapult.
type PlayerInfo struct {
	PlayerID string `json:"player_id"`
	ClientID string `json:"client_id,omitempty"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
	Alive    bool   `json:"alive"`
}

// SeatSpec represents an online browser player seat preserved across rematches.
type SeatSpec struct {
	ClientID string `json:"client_id,omitempty"`
	Name     string `json:"name"`
}

type clientSeat struct {
	clientID      string
	preferredName string
	playerID      string
	updatedAt     time.Time
}

// Manager coordinates human-controlled catapults across multiple browsers, match lifecycles, and HTTP APIs.
type Manager struct {
	mu            sync.RWMutex
	nextID        int
	players       map[string]*HumanBot
	playerClients map[string]string
	order         []string
	seats         map[string]*clientSeat
	seatOrder     []string
	activeGround  *core.Ground
	onAutoStart   func(clientID, name string) (*HumanBot, error)
}

func NewManager() *Manager {
	return &Manager{
		players:       make(map[string]*HumanBot),
		playerClients: make(map[string]string),
		seats:         make(map[string]*clientSeat),
	}
}

// SetAutoStartHook configures an optional legacy callback invoked when a user tries to spawn while idle.
func (m *Manager) SetAutoStartHook(fn func(name string) (*HumanBot, error)) {
	m.mu.Lock()
	if fn == nil {
		m.onAutoStart = nil
	} else {
		m.onAutoStart = func(_ string, name string) (*HumanBot, error) {
			return fn(name)
		}
	}
	m.mu.Unlock()
}

// SetAutoStartClientHook configures an optional client-aware callback invoked when a browser spawns while idle.
func (m *Manager) SetAutoStartClientHook(fn func(clientID, name string) (*HumanBot, error)) {
	m.mu.Lock()
	m.onAutoStart = fn
	m.mu.Unlock()
}

// Reset stops all active match HumanBots and clears per-match bindings while keeping online browser seats.
func (m *Manager) Reset() {
	m.mu.Lock()
	old := make([]*HumanBot, 0, len(m.players))
	for _, p := range m.players {
		old = append(old, p)
	}
	m.players = make(map[string]*HumanBot)
	m.playerClients = make(map[string]string)
	m.order = m.order[:0]
	m.activeGround = nil
	for _, seat := range m.seats {
		seat.playerID = ""
	}
	m.mu.Unlock()

	for _, p := range old {
		if p != nil {
			p.Stop()
		}
	}
}

// ClearSeats removes all remembered browser seats in addition to resetting active players.
func (m *Manager) ClearSeats() {
	m.Reset()
	m.mu.Lock()
	m.seats = make(map[string]*clientSeat)
	m.seatOrder = m.seatOrder[:0]
	m.mu.Unlock()
}

// AttachGround binds the currently running Ground so mid-match spawns and retires can be enqueued.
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

// ActiveGround returns the currently attached battle ground, or nil if no match is running.
func (m *Manager) ActiveGround() *core.Ground {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeGround
}

// UpdateSeatForMatchStart updates or removes a browser seat before starting a new match.
func (m *Manager) UpdateSeatForMatchStart(clientID string, join *bool, humanName *string) {
	cleanCID := strings.TrimSpace(clientID)
	if cleanCID == "" || join == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if !*join {
		m.deleteSeatLocked(cleanCID)
		return
	}

	now := time.Now()
	seat, ok := m.seats[cleanCID]
	if !ok {
		seat = &clientSeat{
			clientID:  cleanCID,
			updatedAt: now,
		}
		m.seats[cleanCID] = seat
		m.seatOrder = append(m.seatOrder, cleanCID)
	} else {
		seat.updatedAt = now
	}
	if humanName != nil {
		seat.preferredName = strings.TrimSpace(*humanName)
	}
}

// ActiveSeats returns all non-expired joined browser seats in join order.
// When onlyClientID is non-empty, only that client's seat (if active) is returned.
func (m *Manager) ActiveSeats(onlyClientID string) []SeatSpec {
	onlyCID := strings.TrimSpace(onlyClientID)
	now := time.Now()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.pruneExpiredSeatsLocked(now)

	out := make([]SeatSpec, 0, len(m.seatOrder))
	for _, cid := range m.seatOrder {
		seat, ok := m.seats[cid]
		if !ok {
			continue
		}
		if onlyCID != "" && cid != onlyCID {
			continue
		}
		out = append(out, SeatSpec{
			ClientID: seat.clientID,
			Name:     seat.preferredName,
		})
	}
	return out
}

func (m *Manager) pruneExpiredSeatsLocked(now time.Time) {
	kept := m.seatOrder[:0]
	for _, cid := range m.seatOrder {
		seat, ok := m.seats[cid]
		if !ok {
			continue
		}
		hasActiveBot := false
		if seat.playerID != "" {
			if b, exists := m.players[seat.playerID]; exists && !b.IsStopped() {
				hasActiveBot = true
			}
		}
		if !hasActiveBot && now.Sub(seat.updatedAt) > seatIdleTTL {
			delete(m.seats, cid)
			continue
		}
		kept = append(kept, cid)
	}
	m.seatOrder = kept
}

func (m *Manager) deleteSeatLocked(clientID string) {
	if clientID == "" {
		return
	}
	delete(m.seats, clientID)
	kept := m.seatOrder[:0]
	for _, cid := range m.seatOrder {
		if cid != clientID {
			kept = append(kept, cid)
		}
	}
	m.seatOrder = kept
}

// IsDefaultPlayerName reports whether s matches auto-generated "Player-<N>" naming.
func IsDefaultPlayerName(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) <= 7 || !strings.EqualFold(s[:7], "Player-") {
		return false
	}
	n, err := strconv.Atoi(s[7:])
	return err == nil && n >= 1
}

// AllocateUniqueName picks a catapult display name that does not collide (case-insensitively) with taken.
func AllocateUniqueName(requested string, taken map[string]bool) string {
	clean := strings.TrimSpace(requested)
	isTaken := func(cand string) bool {
		return taken[strings.ToLower(cand)]
	}
	if clean != "" && !isTaken(clean) {
		return clean
	}
	if clean == "" || IsDefaultPlayerName(clean) {
		for i := 1; ; i++ {
			cand := fmt.Sprintf("Player-%d", i)
			if !isTaken(cand) {
				return cand
			}
		}
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", clean, i)
		if !isTaken(cand) {
			return cand
		}
	}
}

func (m *Manager) allocateUniqueNameLocked(requested string, extraReserved []string) string {
	taken := make(map[string]bool, len(m.players)+len(extraReserved)+8)
	for _, p := range m.players {
		if p != nil {
			taken[strings.ToLower(p.GetName())] = true
		}
	}
	if m.activeGround != nil {
		for _, n := range m.activeGround.CatapultNames() {
			taken[strings.ToLower(n)] = true
		}
	}
	for _, n := range extraReserved {
		if s := strings.TrimSpace(n); s != "" {
			taken[strings.ToLower(s)] = true
		}
	}
	return AllocateUniqueName(requested, taken)
}

// CreateInitialPlayer creates and registers a HumanBot before match start.
func (m *Manager) CreateInitialPlayer(name string) *HumanBot {
	return m.CreateInitialPlayerForClient("", name, nil)
}

// CreateInitialPlayerForClient creates and registers a HumanBot bound to an optional browser clientID.
func (m *Manager) CreateInitialPlayerForClient(clientID, name string, reservedNames []string) *HumanBot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.createLocked(strings.TrimSpace(clientID), name, reservedNames)
}

func (m *Manager) createLocked(clientID, name string, reservedNames []string) *HumanBot {
	m.nextID++
	id := fmt.Sprintf("human-%d", m.nextID)
	uniqueName := m.allocateUniqueNameLocked(name, reservedNames)
	bot := NewHumanBot(id, uniqueName)
	m.players[id] = bot
	m.order = append(m.order, id)

	if clientID != "" {
		m.playerClients[id] = clientID
		now := time.Now()
		seat, ok := m.seats[clientID]
		if !ok {
			pref := strings.TrimSpace(name)
			if IsDefaultPlayerName(pref) {
				pref = ""
			}
			seat = &clientSeat{
				clientID:      clientID,
				preferredName: pref,
				playerID:      id,
				updatedAt:     now,
			}
			m.seats[clientID] = seat
			m.seatOrder = append(m.seatOrder, clientID)
		} else {
			seat.playerID = id
			seat.updatedAt = now
		}
	}
	return bot
}

// SpawnPlayer dynamically adds a human-controlled catapult into the running match.
func (m *Manager) SpawnPlayer(ctx context.Context, name string, pos *ui.Vector) (*HumanBot, error) {
	return m.SpawnPlayerForClient(ctx, "", name, pos)
}

// SpawnPlayerForClient dynamically spawns (or re-attaches to) a human-controlled catapult for a browser clientID.
func (m *Manager) SpawnPlayerForClient(ctx context.Context, clientID, name string, pos *ui.Vector) (*HumanBot, error) {
	cleanCID := strings.TrimSpace(clientID)
	cleanName := strings.TrimSpace(name)

	m.mu.Lock()
	g := m.activeGround
	autoStart := m.onAutoStart
	if g != nil && cleanCID != "" {
		if seat, ok := m.seats[cleanCID]; ok && seat.playerID != "" {
			if existing, exists := m.players[seat.playerID]; exists && !existing.IsStopped() && g.IsPlayerAlive(existing.ID()) {
				seat.updatedAt = time.Now()
				m.mu.Unlock()
				return existing, nil
			}
		}
	}
	m.mu.Unlock()

	if g == nil {
		if autoStart != nil {
			return autoStart(cleanCID, cleanName)
		}
		return nil, errors.New("no active match running")
	}

	var oldDeadBot *HumanBot
	m.mu.Lock()
	g = m.activeGround
	if g == nil {
		m.mu.Unlock()
		if autoStart != nil {
			return autoStart(cleanCID, cleanName)
		}
		return nil, errors.New("no active match running")
	}

	reqName := cleanName
	if cleanCID != "" {
		if seat, ok := m.seats[cleanCID]; ok {
			if seat.playerID != "" {
				if existing, exists := m.players[seat.playerID]; exists {
					if !existing.IsStopped() && g.IsPlayerAlive(existing.ID()) {
						seat.updatedAt = time.Now()
						m.mu.Unlock()
						return existing, nil
					}
					oldDeadBot = existing
					delete(m.players, seat.playerID)
					delete(m.playerClients, seat.playerID)
				}
			}
			if reqName != "" {
				seat.preferredName = reqName
			} else {
				reqName = seat.preferredName
			}
		}
	}
	bot := m.createLocked(cleanCID, reqName, nil)
	m.mu.Unlock()

	if oldDeadBot != nil {
		oldDeadBot.Stop()
	}

	if _, err := g.EnqueueSpawn(ctx, bot, "human", bot.ID(), pos); err != nil {
		m.cleanupFailedSpawn(bot.ID())
		return nil, err
	}
	return bot, nil
}

func (m *Manager) cleanupFailedSpawn(playerID string) {
	m.mu.Lock()
	bot, ok := m.players[playerID]
	if ok {
		delete(m.players, playerID)
	}
	if cid, hasCID := m.playerClients[playerID]; hasCID {
		delete(m.playerClients, playerID)
		if seat, exists := m.seats[cid]; exists && seat.playerID == playerID {
			seat.playerID = ""
		}
	}
	m.mu.Unlock()
	if ok && bot != nil {
		bot.Stop()
	}
}

// Get returns a registered HumanBot by player_id.
func (m *Manager) Get(playerID string) (*HumanBot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.players[playerID]
	return b, ok
}

// GetByClientID looks up the HumanBot and PlayerInfo currently bound to a browser client_id.
func (m *Manager) GetByClientID(clientID string) (*HumanBot, PlayerInfo, bool) {
	cleanCID := strings.TrimSpace(clientID)
	if cleanCID == "" {
		return nil, PlayerInfo{}, false
	}
	m.mu.RLock()
	seat, ok := m.seats[cleanCID]
	if !ok || seat.playerID == "" {
		m.mu.RUnlock()
		return nil, PlayerInfo{}, false
	}
	bot, exists := m.players[seat.playerID]
	g := m.activeGround
	m.mu.RUnlock()

	if !exists || bot == nil {
		return nil, PlayerInfo{}, false
	}
	active := !bot.IsStopped()
	alive := active && (g == nil || g.IsPlayerAlive(bot.ID()))
	return bot, PlayerInfo{
		PlayerID: bot.ID(),
		ClientID: cleanCID,
		Name:     bot.GetName(),
		Active:   active,
		Alive:    alive,
	}, true
}

// RemovePlayer stops and removes a player controller and retires its catapult.
func (m *Manager) RemovePlayer(playerID string) bool {
	return m.RemovePlayerForClient("", playerID)
}

// RemovePlayerForClient removes a player's seat and retires its active catapult on the battle ground.
func (m *Manager) RemovePlayerForClient(clientID, playerID string) bool {
	cleanCID := strings.TrimSpace(clientID)
	targetPID := strings.TrimSpace(playerID)

	m.mu.Lock()
	if targetPID == "" && cleanCID != "" {
		if seat, ok := m.seats[cleanCID]; ok {
			targetPID = seat.playerID
		}
	}
	if cleanCID == "" && targetPID != "" {
		cleanCID = m.playerClients[targetPID]
	}

	removedSeat := false
	if cleanCID != "" {
		if _, ok := m.seats[cleanCID]; ok {
			removedSeat = true
		}
		m.deleteSeatLocked(cleanCID)
	}
	if targetPID != "" {
		for cid, seat := range m.seats {
			if seat.playerID == targetPID {
				m.deleteSeatLocked(cid)
				removedSeat = true
			}
		}
	}

	bot, ok := m.players[targetPID]
	if ok {
		delete(m.players, targetPID)
		delete(m.playerClients, targetPID)
	}
	g := m.activeGround
	m.mu.Unlock()

	if ok && bot != nil {
		zero := 0.0
		bot.ApplyInput(InputPayload{
			PlayerID:        targetPID,
			LeftWheelForce:  &zero,
			RightWheelForce: &zero,
		})
		bot.Stop()
	}
	if g != nil && targetPID != "" {
		g.EnqueueRetirePlayer(targetPID)
	}
	return ok || removedSeat
}

// List returns metadata for all registered players in the current match.
func (m *Manager) List() []PlayerInfo {
	m.mu.RLock()
	entries := make([]struct {
		bot *HumanBot
		cid string
	}, 0, len(m.players))
	for _, id := range m.order {
		if b, ok := m.players[id]; ok {
			entries = append(entries, struct {
				bot *HumanBot
				cid string
			}{bot: b, cid: m.playerClients[id]})
		}
	}
	g := m.activeGround
	m.mu.RUnlock()

	res := make([]PlayerInfo, 0, len(entries))
	for _, e := range entries {
		active := !e.bot.IsStopped()
		alive := active && (g == nil || g.IsPlayerAlive(e.bot.ID()))
		res = append(res, PlayerInfo{
			PlayerID: e.bot.ID(),
			ClientID: e.cid,
			Name:     e.bot.GetName(),
			Active:   active,
			Alive:    alive,
		})
	}
	return res
}

// RegisterRoutes attaches player control HTTP endpoints.
func (m *Manager) RegisterRoutes(register func(pattern string, handler http.HandlerFunc)) {
	register("/api/player/spawn", m.handleSpawn)
	register("/api/player/input", m.handleInput)
	register("/api/player/remove", m.handleRemove)
	register("/api/player/list", m.handleList)
	register("/api/player/me", m.handleMe)
}

type spawnHTTPRequest struct {
	ClientID string `json:"client_id,omitempty"`
	Name     string `json:"name"`
	Pos      *struct {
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
	bot, err := m.SpawnPlayerForClient(r.Context(), req.ClientID, req.Name, pos)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"player_id": bot.ID(),
		"client_id": strings.TrimSpace(req.ClientID),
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

	m.mu.Lock()
	g := m.activeGround
	if cid, hasCID := m.playerClients[payload.PlayerID]; hasCID {
		if seat, exists := m.seats[cid]; exists {
			seat.updatedAt = time.Now()
		}
	}
	m.mu.Unlock()

	if payload.TurretLocked != nil && g != nil {
		g.SetPlayerTurretLocked(payload.PlayerID, *payload.TurretLocked)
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
		ClientID string `json:"client_id,omitempty"`
		PlayerID string `json:"player_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	removed := m.RemovePlayerForClient(req.ClientID, req.PlayerID)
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

func (m *Manager) handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "GET required"})
		return
	}
	cid := strings.TrimSpace(r.URL.Query().Get("client_id"))
	_, info, ok := m.GetByClientID(cid)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    true,
			"found": false,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"found":  true,
		"player": info,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
