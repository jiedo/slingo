package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"slingo/ai/bots"
	"slingo/core"
	"slingo/glog"
	"slingo/player"
	"slingo/remote"
	"slingo/ui"
)

// HumanPlayerSeat associates an initial human-controlled catapult with an optional browser client_id.
type HumanPlayerSeat struct {
	ClientID string `json:"client_id,omitempty"`
	Name     string `json:"name"`
}

// MatchConfig defines all parameters required to run a single headless or live match.
type MatchConfig struct {
	Seed              int64             `json:"seed"`
	Terrain           string            `json:"terrain"`
	Wind              bool              `json:"wind"`
	Bots              []string          `json:"bots"`
	HumanPlayers      []string          `json:"human_players,omitempty"`
	HumanSeats        []HumanPlayerSeat `json:"human_seats,omitempty"`
	RemoteBots        int               `json:"remote_bots"`
	TickMs            int               `json:"tick_ms"`
	MaxTicks          int               `json:"max_ticks"`
	EnergyRegen       float64           `json:"energy_regen"`
	EnergyPacks       *bool             `json:"energy_packs,omitempty"`
	EnergyPackAmount  int               `json:"energy_pack_amount"`
	EnergyPackRespawn int               `json:"energy_pack_respawn"`
	AmmoPacks         *bool             `json:"ammo_packs,omitempty"`
	AmmoPackRespawn   int               `json:"ammo_pack_respawn"`
	RepairEnabled     bool              `json:"repair_enabled"`
	RepairCost        int               `json:"repair_cost"`
	Bunkers           *int              `json:"bunkers,omitempty"`
}

// MatchResult captures the outcome of a completed or cancelled match.
type MatchResult struct {
	MatchID   int    `json:"match_id,omitempty"`
	Seed      int64  `json:"seed"`
	Ticks     int    `json:"ticks"`
	GameOver  bool   `json:"game_over"`
	Winner    string `json:"winner,omitempty"`
	Cancelled bool   `json:"cancelled,omitempty"`
	Summary   string `json:"summary,omitempty"`
}

func plannedBotDisplayNames(kinds []string) []string {
	counts := make(map[string]int, len(kinds))
	allIbot := len(kinds) > 0
	for _, k := range kinds {
		counts[k]++
		if k != "ibot" {
			allIbot = false
		}
	}
	seen := make(map[string]int, len(kinds))
	names := make([]string, 0, len(kinds))
	for idx, k := range kinds {
		seen[k]++
		displayName := k
		if allIbot {
			displayName = defaultIbotName(idx)
		} else if counts[k] > 1 {
			displayName = fmt.Sprintf("%s-%d", k, seen[k])
		}
		names = append(names, displayName)
	}
	return names
}

// Normalize validates and fills default values for a MatchConfig.
func (c MatchConfig) Normalize() (MatchConfig, error) {
	out := c
	out.Terrain = strings.ToLower(strings.TrimSpace(out.Terrain))
	if out.Terrain == "" {
		out.Terrain = "hills"
	}
	if out.Terrain != "hills" && out.Terrain != "flat" {
		return out, fmt.Errorf("invalid terrain mode %q (must be hills or flat)", out.Terrain)
	}
	if out.TickMs < 0 {
		out.TickMs = 0
	}
	if out.MaxTicks <= 0 {
		out.MaxTicks = 2000000
	}
	if out.RemoteBots < 0 {
		out.RemoteBots = 0
	}
	if out.EnergyRegen < 0 {
		return out, fmt.Errorf("invalid energy_regen %.2f (must be >= 0)", out.EnergyRegen)
	}
	if out.RepairCost < 0 {
		return out, fmt.Errorf("invalid repair_cost %d (must be >= 0)", out.RepairCost)
	}
	if out.RepairCost == 0 {
		out.RepairCost = core.RepairEnergyPerLife
	}
	if out.EnergyPacks == nil {
		enabled := true
		out.EnergyPacks = &enabled
	}
	if out.EnergyPackAmount <= 0 {
		out.EnergyPackAmount = core.DefaultEnergyPackAmount
	}
	if out.EnergyPackRespawn < 0 {
		out.EnergyPackRespawn = 0
	}
	if out.EnergyPackRespawn == 0 {
		out.EnergyPackRespawn = core.DefaultEnergyPackRespawnTicks
	}
	if out.AmmoPacks == nil {
		enabled := true
		out.AmmoPacks = &enabled
	}
	if out.AmmoPackRespawn < 0 {
		out.AmmoPackRespawn = 0
	}
	if out.AmmoPackRespawn == 0 {
		out.AmmoPackRespawn = core.DefaultAmmoPackRespawnTicks
	}
	if out.Bunkers == nil {
		v := core.DefaultBunkerCount
		out.Bunkers = &v
	} else {
		v := *out.Bunkers
		if v < 0 || v > core.MaxBunkerCount {
			return out, fmt.Errorf("invalid bunkers count %d (must be 0..%d)", v, core.MaxBunkerCount)
		}
		out.Bunkers = &v
	}

	cleanedBots := make([]string, 0, len(out.Bots))
	for _, b := range out.Bots {
		k := strings.ToLower(strings.TrimSpace(b))
		if k == "" {
			continue
		}
		if _, err := bots.NewByKind(k, k); err != nil {
			return out, err
		}
		cleanedBots = append(cleanedBots, k)
	}
	out.Bots = cleanedBots

	taken := make(map[string]bool, len(out.Bots)+len(out.HumanSeats)+len(out.HumanPlayers))
	for _, aiName := range plannedBotDisplayNames(out.Bots) {
		taken[strings.ToLower(aiName)] = true
	}

	if len(out.HumanSeats) > 0 {
		seats := make([]HumanPlayerSeat, 0, len(out.HumanSeats))
		names := make([]string, 0, len(out.HumanSeats))
		for _, s := range out.HumanSeats {
			cid := strings.TrimSpace(s.ClientID)
			rawName := strings.TrimSpace(s.Name)
			if cid == "" && rawName == "" {
				continue
			}
			resolved := player.AllocateUniqueName(rawName, taken)
			taken[strings.ToLower(resolved)] = true
			seats = append(seats, HumanPlayerSeat{
				ClientID: cid,
				Name:     resolved,
			})
			names = append(names, resolved)
		}
		out.HumanSeats = seats
		out.HumanPlayers = names
	} else {
		seats := make([]HumanPlayerSeat, 0, len(out.HumanPlayers))
		names := make([]string, 0, len(out.HumanPlayers))
		for _, h := range out.HumanPlayers {
			rawName := strings.TrimSpace(h)
			if rawName == "" {
				continue
			}
			resolved := player.AllocateUniqueName(rawName, taken)
			taken[strings.ToLower(resolved)] = true
			seats = append(seats, HumanPlayerSeat{Name: resolved})
			names = append(names, resolved)
		}
		out.HumanSeats = seats
		out.HumanPlayers = names
	}

	if len(out.Bots)+out.RemoteBots+len(out.HumanPlayers) == 0 {
		return out, errors.New("at least 1 local, human, or remote bot is required")
	}
	if out.Seed == 0 {
		out.Seed = time.Now().UnixNano()
	}
	return out, nil
}

// ParseBotKinds converts CLI -bots / -local-bots flags into a validated list of bot kinds.
func ParseBotKinds(botsFlag string, localCount int) ([]string, error) {
	trimmed := strings.TrimSpace(botsFlag)
	if trimmed == "" {
		if localCount < 0 {
			localCount = 0
		}
		res := make([]string, 0, localCount)
		for i := 0; i < localCount; i++ {
			res = append(res, "ibot")
		}
		return res, nil
	}

	rawParts := strings.Split(trimmed, ",")
	kinds := make([]string, 0, len(rawParts))
	for _, p := range rawParts {
		k := strings.ToLower(strings.TrimSpace(p))
		if k == "" {
			continue
		}
		if _, err := bots.NewByKind(k, k); err != nil {
			return nil, err
		}
		kinds = append(kinds, k)
	}
	return kinds, nil
}

func defaultIbotName(idx int) string {
	names := []string{"ibot-alpha", "ibot-beta", "ibot-gamma", "ibot-delta"}
	if idx < len(names) {
		return names[idx]
	}
	return fmt.Sprintf("ibot-%d", idx+1)
}

// InstantiateBots creates fresh ui.AI instances with disambiguated display names.
func InstantiateBots(kinds []string) ([]ui.AI, error) {
	names := plannedBotDisplayNames(kinds)
	res := make([]ui.AI, 0, len(kinds))
	for idx, k := range kinds {
		b, err := bots.NewByKind(k, names[idx])
		if err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	return res, nil
}

// RunMatch executes a complete, isolated match on a fresh core.Ground.
// It is fully headless-compatible and has no dependency on HTTP or web viewers.
func RunMatch(
	ctx context.Context,
	cfg MatchConfig,
	remoteMgr *remote.Manager,
	onFrame func(core.FrameSnapshot),
	onState func(state string),
) (MatchResult, error) {
	return RunMatchWithPlayers(ctx, cfg, remoteMgr, nil, onFrame, onState)
}

// PauseController coordinates pausing and resuming a running simulation loop.
type PauseController struct {
	mu       sync.Mutex
	paused   bool
	resumeCh chan struct{}
}

// NewPauseController creates an unpaused controller.
func NewPauseController() *PauseController {
	return &PauseController{}
}

// SetPaused updates the pause state and wakes waiters when resuming.
func (p *PauseController) SetPaused(paused bool) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if paused == p.paused {
		return
	}
	p.paused = paused
	if paused {
		p.resumeCh = make(chan struct{})
	} else if p.resumeCh != nil {
		close(p.resumeCh)
		p.resumeCh = nil
	}
}

// IsPaused reports whether the controller is currently paused.
func (p *PauseController) IsPaused() bool {
	if p == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused
}

// WaitIfPaused blocks while paused until resumed or ctx is cancelled.
// Returns true if ctx was cancelled.
func (p *PauseController) WaitIfPaused(ctx context.Context) bool {
	if p == nil {
		return ctx.Err() != nil
	}
	for {
		p.mu.Lock()
		if !p.paused {
			p.mu.Unlock()
			return ctx.Err() != nil
		}
		ch := p.resumeCh
		p.mu.Unlock()

		select {
		case <-ctx.Done():
			return true
		case <-ch:
		}
	}
}

// RunMatchWithPlayers executes a match with optional human-controlled browser players.
func RunMatchWithPlayers(
	ctx context.Context,
	cfg MatchConfig,
	remoteMgr *remote.Manager,
	playerMgr *player.Manager,
	onFrame func(core.FrameSnapshot),
	onState func(state string),
) (MatchResult, error) {
	return RunMatchWithControl(ctx, cfg, remoteMgr, playerMgr, nil, onFrame, onState)
}

// RunMatchWithControl executes a match with optional human players and pause control.
func RunMatchWithControl(
	ctx context.Context,
	cfg MatchConfig,
	remoteMgr *remote.Manager,
	playerMgr *player.Manager,
	pauseCtrl *PauseController,
	onFrame func(core.FrameSnapshot),
	onState func(state string),
) (MatchResult, error) {
	cfg, err := cfg.Normalize()
	if err != nil {
		return MatchResult{}, err
	}

	localRoster, err := InstantiateBots(cfg.Bots)
	if err != nil {
		return MatchResult{}, err
	}

	g := core.NewGround()
	g.SetSeed(cfg.Seed)
	g.ConfigureEnvironment(cfg.Terrain, cfg.Wind)
	bunkerCount := core.DefaultBunkerCount
	if cfg.Bunkers != nil {
		bunkerCount = *cfg.Bunkers
	}
	g.ConfigureBunkers(bunkerCount)
	g.ConfigureRecovery(cfg.EnergyRegen, cfg.RepairEnabled, cfg.RepairCost)
	energyPacksEnabled := cfg.EnergyPacks == nil || *cfg.EnergyPacks
	g.ConfigureEnergyPacks(
		energyPacksEnabled,
		core.DefaultEnergyPackCount,
		core.DefaultEnergyPackMax,
		cfg.EnergyPackAmount,
		cfg.EnergyPackRespawn,
	)
	ammoPacksEnabled := cfg.AmmoPacks == nil || *cfg.AmmoPacks
	g.ConfigureAmmoPacks(
		ammoPacksEnabled,
		core.DefaultAmmoPackCount,
		core.DefaultAmmoPackMax,
		cfg.AmmoPackRespawn,
	)

	// Scatter neutral ammo across inner and mid rings for sustained foraging & ammo-hit mechanics
	neutralAmmo := []struct {
		mat ui.Material
		x   float64
		y   float64
	}{
		{ui.Plumbum, 0, 0},
		{ui.Plumbum, -14, 12},
		{ui.Plumbum, 14, -12},
		{ui.Plumbum, 55, 45},
		{ui.Plumbum, -55, -45},
		{ui.Plumbum, -55, 45},
		{ui.Plumbum, 55, -45},
		{ui.Stone, -8, -10},
		{ui.Stone, 8, 10},
		{ui.Stone, -24, -18},
		{ui.Stone, 24, 18},
		{ui.Stone, 70, 0},
		{ui.Stone, -70, 0},
		{ui.Stone, 0, 70},
		{ui.Stone, 0, -70},
	}
	for _, a := range neutralAmmo {
		if g.IsPointInsideAnyBunker(a.x, a.y, 4.0) {
			continue
		}
		g.NewBall(a.mat, ui.Vector{X: a.x, Y: a.y, Z: 0}, false)
	}

	g.SetRespawnEnabled(true)

	totalBots := len(localRoster) + cfg.RemoteBots + len(cfg.HumanSeats)
	spawnIdx := 0

	glog.Infof("match starting (seed=%d, terrain=%s, wind=%v, energy_regen=%.2f, repair=%v, repair_cost=%d, tick=%dms, max-ticks=%d, local=%d, human=%d, remote=%d)",
		cfg.Seed, cfg.Terrain, cfg.Wind, cfg.EnergyRegen, cfg.RepairEnabled, cfg.RepairCost, cfg.TickMs, cfg.MaxTicks, len(localRoster), len(cfg.HumanSeats), cfg.RemoteBots)

	aiNames := make([]string, 0, len(localRoster))
	for _, bot := range localRoster {
		bot.Init()
		cata := g.New_catapult_at(spawnIdx, totalBots)
		spawnIdx++
		cata.SetController("ai", "")
		cata.Bot = bot
		aiNames = append(aiNames, bot.GetName())
		glog.Infof("local bot(%s) in.", bot.GetName())
	}

	if len(cfg.HumanSeats) > 0 {
		if playerMgr == nil {
			playerMgr = player.NewManager()
		}
		for _, seat := range cfg.HumanSeats {
			hb := playerMgr.CreateInitialPlayerForClient(seat.ClientID, seat.Name, aiNames)
			hb.Init()
			cata := g.New_catapult_at(spawnIdx, totalBots)
			spawnIdx++
			cata.SetController("human", hb.ID())
			cata.Bot = hb
			glog.Infof("human player(%s, id=%s, client=%s) in.", hb.GetName(), hb.ID(), seat.ClientID)
		}
	}

	// Ensure all catapult goroutines are cleaned up even if cancelled while waiting for remote bots
	defer g.Stop_all_catapults()

	if cfg.RemoteBots > 0 {
		if remoteMgr == nil {
			return MatchResult{}, errors.New("remote bots requested but remote manager is nil")
		}
		if onState != nil {
			onState("waiting_remote")
		}
		glog.Infof("waiting for %d remote bot(s) to join...", cfg.RemoteBots)
		joined, err := remoteMgr.WaitAllJoined(ctx)
		if err != nil {
			return MatchResult{Seed: cfg.Seed, Cancelled: true}, nil
		}
		for _, rb := range joined {
			cata := g.New_catapult_at(spawnIdx, totalBots)
			spawnIdx++
			cata.Bot = rb
			glog.Infof("remote bot(%s, id=%s) in.", rb.GetName(), rb.ID())
		}
	}

	g.Start_all_catapults()
	if playerMgr != nil {
		playerMgr.AttachGround(g)
		defer playerMgr.DetachGround(g)
	}
	if onState != nil {
		onState("running")
	}

	var lastSnap core.FrameSnapshot
	emit := func() {
		lastSnap = g.Snapshot()
		if onFrame != nil {
			onFrame(lastSnap)
		}
	}

	// Emit initial frame (tick 0)
	emit()

	tickDur := time.Duration(cfg.TickMs) * time.Millisecond
	cancelled := false

	for g.Tick() < cfg.MaxTicks {
		if ctx.Err() != nil {
			cancelled = true
			break
		}
		if pauseCtrl != nil && pauseCtrl.WaitIfPaused(ctx) {
			cancelled = true
			break
		}

		g.ProcessPendingSpawns()
		g.Step_all_catapults()
		g.Update_ground()
		emit()
		g.Refresh_ground()

		if g.IsGameOver() {
			break
		}

		if tickDur > 0 {
			timer := time.NewTimer(tickDur)
			select {
			case <-ctx.Done():
				timer.Stop()
				cancelled = true
			case <-timer.C:
			}
			if cancelled {
				break
			}
		}
	}

	g.Stop_all_catapults()

	res := MatchResult{
		Seed:      cfg.Seed,
		Ticks:     g.Tick(),
		GameOver:  g.IsGameOver(),
		Winner:    lastSnap.Winner,
		Cancelled: cancelled,
		Summary:   g.Summary(),
	}
	return res, nil
}
