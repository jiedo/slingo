package core

import (
	"math"
	"math/rand"
	"sync"

	"slingo/ui"
)

type EnergyPack struct {
	id       int
	pos      ui.Vector
	amount   int
	radius   float64
	consumed bool
}

type AmmoPack struct {
	id       int
	pos      ui.Vector
	radius   float64
	consumed bool
}

type Ball struct {
	id         int
	is_carried bool
	in_flight  bool
	rolling    bool
	destroyed  bool
	bounces    int

	// update by physics engine
	speed   ui.Vector
	pos     ui.Vector
	prevPos ui.Vector

	material ui.Material
	weight   int
	size     int
	radius   float64

	// shooter grace period to avoid instant self-hit at muzzle
	owner      *Catapult
	graceTicks int

	// bunker-fired projectile metadata
	bunkerOwnerID int
	isMortar      bool
	splashRadius  float64
	splashDamage  int
	isInterceptor bool
}

type Instruction struct {
	name        string
	stage       int
	parameter   interface{}
	result      interface{}
	result_chan chan interface{}
}

type Catapult struct {
	mu sync.RWMutex

	// update by physics engine
	left_wheel_speed  ui.Vector
	right_wheel_speed ui.Vector
	pos               ui.Vector
	prevPos           ui.Vector
	// change with speed (degrees, [0, 360))
	direction float64
	// scalar wheel speeds along vehicle heading
	left_speed_scalar  float64
	right_speed_scalar float64

	// bot can set direct
	left_wheel_force  float64
	right_wheel_force float64
	aim_direction     float64
	aim_elevation     float64
	turretLocked      bool
	aimOverrideTicks  int

	// communicate with bot
	command_chan     chan ui.Command
	instruction_chan chan Instruction
	done_chan        chan struct{}
	stopOnce         sync.Once

	// control by bot
	load_slot *Ball
	balls     []*Ball

	// bot ai
	life             int
	max_life         int
	energy           int
	energyRegenCarry float64
	moveEnergyCarry  float64
	alive            bool
	retired          bool
	deaths           int
	respawns         int
	respawnTicks     int
	Bot              ui.AI

	// owning ground instance
	ground *Ground

	// const
	name             string
	controller       string // "ai" or "human"
	playerID         string
	ownerName        string // non-empty for allied vehicles deployed from a captured bunker
	ownerPlayerID    string // non-empty when owned by a human player
	fromBunkerID     int    // bunker ID that deployed this allied vehicle
	weight           int
	radius           float64
	collisionProfile VehicleCollisionProfile
	capacity_energy  int
	capacity_weight  int
	capacity_size    int
}

// FactionKey returns a stable team identifier shared by a commander, their deployed allied vehicles,
// and their captured bunkers.
func (self *Catapult) FactionKey() string {
	if self == nil {
		return ""
	}
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.factionKeyLocked()
}

func (self *Catapult) factionKeyLocked() string {
	if self.ownerPlayerID != "" {
		return "player:" + self.ownerPlayerID
	}
	if self.playerID != "" {
		return "player:" + self.playerID
	}
	if self.ownerName != "" {
		return "bot:" + self.ownerName
	}
	return "bot:" + self.name
}

// OwnerIdentity returns the (ownerName, ownerPlayerID) that should be credited for captures
// performed by this catapult (returns the commander's identity for deployed allies).
func (self *Catapult) OwnerIdentity() (string, string) {
	if self == nil {
		return "", ""
	}
	self.mu.RLock()
	defer self.mu.RUnlock()
	if self.ownerPlayerID != "" || self.ownerName != "" {
		return self.ownerName, self.ownerPlayerID
	}
	return self.name, self.playerID
}

func sameFaction(a, b *Catapult) bool {
	if a == nil || b == nil {
		return false
	}
	if a == b {
		return true
	}
	ka := a.FactionKey()
	kb := b.FactionKey()
	return ka != "" && ka == kb
}

func (self *Catapult) SetController(controller, playerID string) {
	self.mu.Lock()
	self.controller = controller
	self.playerID = playerID
	if controller == "human" {
		self.turretLocked = false
		self.aimOverrideTicks = 0
	}
	self.mu.Unlock()
}

func (self *Catapult) SetTurretLocked(locked bool) {
	self.mu.Lock()
	self.turretLocked = locked
	self.aimOverrideTicks = 0
	if locked {
		self.aim_direction = self.direction
	}
	self.mu.Unlock()
}

func (self *Catapult) IsTurretLocked() bool {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.turretLocked
}

func (self *Catapult) IsAlive() bool {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.alive && self.life > 0
}

func (self *Catapult) UsedWeight() int {
	total := 0
	for _, b := range self.balls {
		if b != nil && !b.destroyed {
			total += b.weight
		}
	}
	if self.load_slot != nil && !self.load_slot.destroyed {
		total += self.load_slot.weight
	}
	return total
}

func (self *Catapult) UsedSize() int {
	total := 0
	for _, b := range self.balls {
		if b != nil && !b.destroyed {
			total += b.size
		}
	}
	if self.load_slot != nil && !self.load_slot.destroyed {
		total += self.load_slot.size
	}
	return total
}

func (self *Catapult) TotalWeight() int {
	return self.weight + self.UsedWeight()
}

func (self *Catapult) stopGoroutines() {
	self.mu.RLock()
	bot := self.Bot
	self.mu.RUnlock()

	self.stopOnce.Do(func() {
		if self.done_chan != nil {
			close(self.done_chan)
		}
	})
	if bot != nil {
		bot.Stop()
	}
}

func (self *Catapult) kill() {
	self.mu.Lock()
	if !self.alive {
		self.mu.Unlock()
		return
	}
	self.alive = false
	self.life = 0
	self.deaths++
	self.left_wheel_force = 0
	self.right_wheel_force = 0
	self.left_speed_scalar = 0
	self.right_speed_scalar = 0
	self.left_wheel_speed = ui.Vector{}
	self.right_wheel_speed = ui.Vector{}

	// Drop all carried and loaded intact ammo onto the ground around the wreck
	dropped := make([]*Ball, 0, len(self.balls)+1)
	if self.load_slot != nil && !self.load_slot.destroyed {
		dropped = append(dropped, self.load_slot)
	}
	for _, b := range self.balls {
		if b != nil && !b.destroyed {
			dropped = append(dropped, b)
		}
	}
	self.load_slot = nil
	self.balls = self.balls[:0]
	origin := self.pos
	isRetired := self.retired
	self.mu.Unlock()

	g := self.getGround()
	if len(dropped) > 0 && g != nil {
		dropRadius := 1.5
		half := g.halfSize
		for i, b := range dropped {
			angle := float64(i) * (2.0 * math.Pi / float64(len(dropped)))
			x := clampFloat(origin.X+dropRadius*math.Cos(angle), -half, half)
			y := clampFloat(origin.Y+dropRadius*math.Sin(angle), -half, half)
			b.is_carried = false
			b.in_flight = false
			b.rolling = false
			b.bounces = 0
			b.speed = ui.Vector{}
			b.owner = nil
			b.pos = ui.Vector{
				X: x,
				Y: y,
				Z: g.HeightAt(x, y),
			}
		}
	}

	// When respawn is enabled (and vehicle was not manually retired), schedule an automatic
	// respawn at a secondary remote respawn point while keeping the bot/controller goroutines alive
	// and paused on instruction_chan.
	if g != nil && g.respawnEnabled && !isRetired {
		self.mu.Lock()
		self.respawnTicks = RespawnDelayTicks
		self.mu.Unlock()
		return
	}

	self.stopGoroutines()
}

type Ground struct {
	name string

	catapults        []*Catapult
	balls            []*Ball
	energyPacks      []*EnergyPack
	ammoPacks        []*AmmoPack
	bunkers          []*Bunker
	mortarWarnings   []*MortarWarning
	bunkerLaserBeams []*BunkerLaserBeam

	// simulation state & environment
	tick                   int
	nextBallID             int
	nextPackID             int
	nextAmmoPackID         int
	energyPacksEnabled     bool
	energyPackMax          int
	energyPackAmount       int
	energyPackRespawnTicks int
	ammoPacksEnabled       bool
	ammoPackMax            int
	ammoPackRespawnTicks   int
	gravity                float64
	friction            float64
	air_drag            float64
	energyRegen         float64
	repairEnabled       bool
	repairEnergyPerLife int
	respawnEnabled      bool
	wind                ui.Vector
	windEnabled bool
	windSpeed   float64
	windAngle   float64
	terrain     *Terrain
	halfSize    float64
	rng         *rand.Rand

	eventMu sync.Mutex
	events  []FrameEvent

	cataMu         sync.RWMutex
	spawnMu        sync.Mutex
	pendingSpawns  []spawnRequest
	pendingRetires []string
	stopOnce       sync.Once
	doneCh         chan struct{}
}

type spawnRequest struct {
	bot           ui.AI
	controller    string
	playerID      string
	ownerName     string
	ownerPlayerID string
	fromBunkerID  int
	pos           *ui.Vector
	facing        *float64
	resultCh      chan *Catapult
}
