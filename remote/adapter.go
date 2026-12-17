package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"slingo/ui"
)

// RemoteBot adapts an external HTTP client to the ui.AI interface.
type RemoteBot struct {
	id           string
	name         string
	command_chan chan ui.Command
	ready_chan   chan struct{}
	readyOnce    sync.Once
	stop_chan    chan struct{}
	stopOnce     sync.Once
}

func NewRemoteBot(id, name string) *RemoteBot {
	return &RemoteBot{
		id:         id,
		name:       name,
		ready_chan: make(chan struct{}),
		stop_chan:  make(chan struct{}),
	}
}

func (b *RemoteBot) ID() string {
	return b.id
}

func (b *RemoteBot) GetName() string {
	return b.name
}

func (b *RemoteBot) Init() {}

func (b *RemoteBot) Start(command_chan chan ui.Command) {
	b.command_chan = command_chan
	b.readyOnce.Do(func() {
		close(b.ready_chan)
	})
	<-b.stop_chan
}

func (b *RemoteBot) Stop() {
	b.stopOnce.Do(func() {
		close(b.stop_chan)
	})
}

func (b *RemoteBot) Execute(ctx context.Context, cmdName string, param interface{}) (interface{}, bool, error) {
	// Wait until the battle starts and command_chan is bound
	select {
	case <-b.ready_chan:
	case <-b.stop_chan:
		return nil, true, nil
	case <-ctx.Done():
		return nil, false, ctx.Err()
	}

	resultChan := make(chan interface{}, 1)
	cmd := ui.Command{
		Name:        cmdName,
		Result_chan: resultChan,
		Parameter:   param,
	}

	select {
	case b.command_chan <- cmd:
	case <-b.stop_chan:
		return nil, true, nil
	case <-ctx.Done():
		return nil, false, ctx.Err()
	}

	select {
	case res := <-resultChan:
		return res, false, nil
	case <-b.stop_chan:
		return nil, true, nil
	case <-ctx.Done():
		return nil, false, ctx.Err()
	}
}

// Manager handles HTTP registration and command routing for external AI processes.
type Manager struct {
	mu          sync.RWMutex
	expected    int
	bots        map[string]*RemoteBot
	joined      []*RemoteBot
	allReady    chan struct{}
	readyClosed bool
}

func NewManager(expected int) *Manager {
	m := &Manager{}
	m.Reset(expected)
	return m
}

// Reset stops any previously joined remote bots and prepares the manager for a new match.
func (m *Manager) Reset(expected int) {
	m.mu.Lock()
	oldBots := make([]*RemoteBot, 0, len(m.joined))
	oldBots = append(oldBots, m.joined...)

	m.expected = expected
	m.bots = make(map[string]*RemoteBot)
	m.joined = make([]*RemoteBot, 0, expected)
	m.allReady = make(chan struct{})
	m.readyClosed = false
	if expected <= 0 {
		close(m.allReady)
		m.readyClosed = true
	}
	m.mu.Unlock()

	for _, b := range oldBots {
		if b != nil {
			b.Stop()
		}
	}
}

// WaitAllJoined blocks until the expected number of remote bots have joined or ctx is cancelled.
func (m *Manager) WaitAllJoined(ctx context.Context) ([]*RemoteBot, error) {
	m.mu.RLock()
	ch := m.allReady
	m.mu.RUnlock()

	select {
	case <-ch:
		m.mu.RLock()
		res := make([]*RemoteBot, len(m.joined))
		copy(res, m.joined)
		m.mu.RUnlock()
		return res, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (m *Manager) RegisterRoutes(register func(pattern string, handler http.HandlerFunc)) {
	register("/api/ai/join", m.handleJoin)
	register("/api/ai/command", m.handleCommand)
}

type joinRequest struct {
	Name string `json:"name"`
}

type joinResponse struct {
	OK    bool   `json:"ok"`
	BotID string `json:"bot_id,omitempty"`
	Name  string `json:"name,omitempty"`
	Error string `json:"error,omitempty"`
}

func (m *Manager) handleJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, joinResponse{OK: false, Error: "POST required"})
		return
	}
	var req joinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, http.ErrBodyReadAfterClose) {
		writeJSON(w, http.StatusBadRequest, joinResponse{OK: false, Error: "invalid JSON body"})
		return
	}

	m.mu.Lock()
	if len(m.joined) >= m.expected {
		m.mu.Unlock()
		writeJSON(w, http.StatusConflict, joinResponse{OK: false, Error: "all remote bot slots are already filled"})
		return
	}
	idx := len(m.joined) + 1
	id := fmt.Sprintf("remote-%d", idx)
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = id
	}
	bot := NewRemoteBot(id, name)
	m.bots[id] = bot
	m.joined = append(m.joined, bot)
	if len(m.joined) >= m.expected && !m.readyClosed {
		close(m.allReady)
		m.readyClosed = true
	}
	m.mu.Unlock()

	writeJSON(w, http.StatusOK, joinResponse{
		OK:    true,
		BotID: id,
		Name:  name,
	})
}

type commandRequest struct {
	BotID     string          `json:"bot_id"`
	Name      string          `json:"name"`
	Parameter json.RawMessage `json:"parameter,omitempty"`
}

type commandResponse struct {
	OK       bool        `json:"ok"`
	GameOver bool        `json:"game_over,omitempty"`
	Result   interface{} `json:"result,omitempty"`
	Error    string      `json:"error,omitempty"`
}

func (m *Manager) handleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, commandResponse{OK: false, Error: "POST required"})
		return
	}
	var req commandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, commandResponse{OK: false, Error: "invalid JSON body"})
		return
	}

	m.mu.RLock()
	bot, ok := m.bots[req.BotID]
	m.mu.RUnlock()
	if !ok {
		writeJSON(w, http.StatusNotFound, commandResponse{OK: false, Error: "unknown bot_id"})
		return
	}

	param, err := decodeCommandParameter(req.Name, req.Parameter)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, commandResponse{OK: false, Error: err.Error()})
		return
	}

	res, gameOver, err := bot.Execute(r.Context(), req.Name, param)
	if err != nil {
		writeJSON(w, http.StatusRequestTimeout, commandResponse{OK: false, Error: err.Error()})
		return
	}
	if gameOver {
		writeJSON(w, http.StatusOK, commandResponse{OK: false, GameOver: true})
		return
	}
	writeJSON(w, http.StatusOK, commandResponse{OK: true, Result: res})
}

func parseMaterial(raw json.RawMessage) (ui.Material, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "stone":
			return ui.Stone, nil
		case "plumbum", "lead":
			return ui.Plumbum, nil
		default:
			return ui.Stone, fmt.Errorf("unknown material: %q", s)
		}
	}
	var n int
	if err := json.Unmarshal(raw, &n); err == nil {
		if n == int(ui.Plumbum) {
			return ui.Plumbum, nil
		}
		return ui.Stone, nil
	}
	return ui.Stone, errors.New("material must be 'stone'/'plumbum' or 0/1")
}

func decodeCommandParameter(name string, raw json.RawMessage) (interface{}, error) {
	switch name {
	case "run":
		var p struct {
			LeftWheelForce  float64 `json:"left_wheel_force"`
			RightWheelForce float64 `json:"right_wheel_force"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("invalid run parameter: %w", err)
		}
		return ui.ParaRun{Left_wheel_force: p.LeftWheelForce, Right_wheel_force: p.RightWheelForce}, nil

	case "aim":
		var p struct {
			Direction float64 `json:"direction"`
			Elevation float64 `json:"elevation"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("invalid aim parameter: %w", err)
		}
		return ui.ParaAim{Direction: p.Direction, Elevation: p.Elevation}, nil

	case "fire":
		var speed float64
		if err := json.Unmarshal(raw, &speed); err == nil {
			return speed, nil
		}
		var obj struct {
			Speed float64 `json:"speed"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("invalid fire parameter: %w", err)
		}
		return obj.Speed, nil

	case "reload":
		if mat, err := parseMaterial(raw); err == nil {
			return mat, nil
		}
		var obj struct {
			Material json.RawMessage `json:"material"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("invalid reload parameter: %w", err)
		}
		return parseMaterial(obj.Material)

	case "pick_up", "throw_away":
		var obj struct {
			Material json.RawMessage `json:"material"`
			Number   int             `json:"number"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("invalid %s parameter: %w", name, err)
		}
		mat, err := parseMaterial(obj.Material)
		if err != nil {
			return nil, err
		}
		return ui.ParaThrowPick{Material: mat, Number: obj.Number}, nil

	case "repair":
		var lp int
		if err := json.Unmarshal(raw, &lp); err == nil {
			return lp, nil
		}
		var obj struct {
			LifePoint int `json:"life_point"`
		}
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("invalid repair parameter: %w", err)
		}
		return obj.LifePoint, nil

	case "scan":
		var p struct {
			Direction float64 `json:"direction"`
			Scope     float64 `json:"scope"`
			Distance  float64 `json:"distance"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("invalid scan parameter: %w", err)
		}
		return ui.ParaScan{Direction: p.Direction, Scope: p.Scope, Distance: p.Distance}, nil

	case "get_state", "get_position", "get_speed", "get_direction",
		"get_wheel_speed", "get_wheel_force", "get_cartridge", "is_loaded", "get_aim":
		return nil, nil

	default:
		return nil, fmt.Errorf("unknown command: %q", name)
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
