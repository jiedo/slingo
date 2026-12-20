package core

import "slingo/ui"

type Vec3Snapshot struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type CatapultSnapshot struct {
	Name            string       `json:"name"`
	Controller      string       `json:"controller,omitempty"`
	PlayerID        string       `json:"player_id,omitempty"`
	Alive           bool         `json:"alive"`
	Life            int          `json:"life"`
	MaxLife         int          `json:"max_life"`
	Energy          int          `json:"energy"`
	CapacityEnergy  int          `json:"capacity_energy"`
	Pos             Vec3Snapshot `json:"pos"`
	Speed           Vec3Snapshot `json:"speed"`
	Direction       float64      `json:"direction"`
	LeftWheelForce  float64      `json:"left_wheel_force"`
	RightWheelForce float64      `json:"right_wheel_force"`
	AimDirection    float64      `json:"aim_direction"`
	AimElevation    float64      `json:"aim_elevation"`
	TurretLocked    bool         `json:"turret_locked,omitempty"`
	Radius          float64      `json:"radius"`
	StoneCount      int          `json:"stone_count"`
	PlumbumCount    int          `json:"plumbum_count"`
	Loaded          bool         `json:"loaded"`
	LoadedMaterial  string       `json:"loaded_material,omitempty"`
}

type BallSnapshot struct {
	ID       int          `json:"id"`
	Material string       `json:"material"`
	InFlight bool         `json:"in_flight"`
	Rolling  bool         `json:"rolling,omitempty"`
	Pos      Vec3Snapshot `json:"pos"`
	Speed    Vec3Snapshot `json:"speed"`
	Radius   float64      `json:"radius"`
}

type FrameEvent struct {
	Type      string       `json:"type"` // fire, hit, shatter, bounce, destroy, scan
	Actor     string       `json:"actor,omitempty"`
	Target    string       `json:"target,omitempty"`
	Pos       Vec3Snapshot `json:"pos"`
	Damage    int          `json:"damage,omitempty"`
	Direction float64      `json:"direction,omitempty"`
	Scope     float64      `json:"scope,omitempty"`
	Distance  float64      `json:"distance,omitempty"`
	Detail    string       `json:"detail,omitempty"`
}

type ObstacleSnapshot struct {
	ID     int     `json:"id"`
	Kind   string  `json:"kind"` // "lava" or "water"
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`      // liquid surface height
	Radius float64 `json:"radius"` // pool radius
	Depth  float64 `json:"depth"`  // basin depth
}

type TerrainSnapshot struct {
	GridSize  int                `json:"grid_size"`
	MinHeight float64            `json:"min_height"`
	MaxHeight float64            `json:"max_height"`
	Heights   []float64          `json:"heights"`
	Frictions []float64          `json:"frictions"`
	Obstacles []ObstacleSnapshot `json:"obstacles,omitempty"`
}

type EnergyPackSnapshot struct {
	ID     int          `json:"id"`
	Pos    Vec3Snapshot `json:"pos"`
	Amount int          `json:"amount"`
	Radius float64      `json:"radius"`
}

type FrameSnapshot struct {
	Tick          int                  `json:"tick"`
	TickDT        float64              `json:"tick_dt"`
	ArenaHalfSize float64              `json:"arena_half_size"`
	GameOver      bool                 `json:"game_over"`
	Winner        string               `json:"winner,omitempty"`
	Wind          Vec3Snapshot         `json:"wind"`
	Terrain       *TerrainSnapshot     `json:"terrain,omitempty"`
	Catapults     []CatapultSnapshot   `json:"catapults"`
	Balls         []BallSnapshot       `json:"balls"`
	EnergyPacks   []EnergyPackSnapshot `json:"energy_packs,omitempty"`
	Events        []FrameEvent         `json:"events,omitempty"`
}

func materialName(m ui.Material) string {
	switch m {
	case ui.Plumbum:
		return "plumbum"
	default:
		return "stone"
	}
}

func toVec3(v ui.Vector) Vec3Snapshot {
	return Vec3Snapshot{X: v.X, Y: v.Y, Z: v.Z}
}

func (self *Ground) recordEvent(ev FrameEvent) {
	self.eventMu.Lock()
	self.events = append(self.events, ev)
	self.eventMu.Unlock()
}

func (self *Ground) clearEvents() {
	self.eventMu.Lock()
	self.events = self.events[:0]
	self.eventMu.Unlock()
}

// Snapshot captures a complete 3D-compatible frame state of the arena.
func (self *Ground) Snapshot() FrameSnapshot {
	catas := make([]CatapultSnapshot, 0, len(self.catapults))
	for _, c := range self.catapults {
		if c == nil {
			continue
		}
		c.mu.RLock()
		stoneCount := 0
		plumbumCount := 0
		for _, b := range c.balls {
			if b == nil || b.destroyed {
				continue
			}
			if b.material == ui.Plumbum {
				plumbumCount++
			} else {
				stoneCount++
			}
		}
		vx := (c.left_wheel_speed.X + c.right_wheel_speed.X) / 2
		vy := (c.left_wheel_speed.Y + c.right_wheel_speed.Y) / 2
		vz := (c.left_wheel_speed.Z + c.right_wheel_speed.Z) / 2
		loadedMat := ""
		if c.load_slot != nil {
			loadedMat = materialName(c.load_slot.material)
		}
		ctrl := c.controller
		if ctrl == "" {
			ctrl = "ai"
		}
		catas = append(catas, CatapultSnapshot{
			Name:            c.name,
			Controller:      ctrl,
			PlayerID:        c.playerID,
			Alive:           c.alive,
			Life:            c.life,
			MaxLife:         c.max_life,
			Energy:          c.energy,
			CapacityEnergy:  c.capacity_energy,
			Pos:             toVec3(c.pos),
			Speed:           Vec3Snapshot{X: vx, Y: vy, Z: vz},
			Direction:       c.direction,
			LeftWheelForce:  c.left_wheel_force,
			RightWheelForce: c.right_wheel_force,
			AimDirection:    c.aim_direction,
			AimElevation:    c.aim_elevation,
			TurretLocked:    c.turretLocked,
			Radius:          c.radius,
			StoneCount:      stoneCount,
			PlumbumCount:    plumbumCount,
			Loaded:          c.load_slot != nil,
			LoadedMaterial:  loadedMat,
		})
		c.mu.RUnlock()
	}

	balls := make([]BallSnapshot, 0, len(self.balls))
	for _, b := range self.balls {
		if b == nil || b.destroyed || b.is_carried {
			continue
		}
		balls = append(balls, BallSnapshot{
			ID:       b.id,
			Material: materialName(b.material),
			InFlight: b.in_flight,
			Rolling:  b.rolling,
			Pos:      toVec3(b.pos),
			Speed:    toVec3(b.speed),
			Radius:   b.radius,
		})
	}

	self.eventMu.Lock()
	evs := make([]FrameEvent, len(self.events))
	copy(evs, self.events)
	self.eventMu.Unlock()

	gameOver := self.IsGameOver()
	winner := ""
	if gameOver {
		alive := self.AliveCatapults()
		if len(alive) == 1 {
			winner = alive[0].name
		}
	}

	packs := make([]EnergyPackSnapshot, 0, len(self.energyPacks))
	for _, p := range self.energyPacks {
		if p == nil || p.consumed {
			continue
		}
		packs = append(packs, EnergyPackSnapshot{
			ID:     p.id,
			Pos:    toVec3(p.pos),
			Amount: p.amount,
			Radius: p.radius,
		})
	}

	var terrainSnap *TerrainSnapshot
	if self.tick == 0 && self.terrain != nil {
		terrainSnap = self.terrain.SampleGrid(self.halfSize, TerrainGridSize)
	}

	return FrameSnapshot{
		Tick:          self.tick,
		TickDT:        TickDT,
		ArenaHalfSize: self.halfSize,
		GameOver:      gameOver,
		Winner:        winner,
		Wind:          toVec3(self.wind),
		Terrain:       terrainSnap,
		Catapults:     catas,
		Balls:         balls,
		EnergyPacks:   packs,
		Events:        evs,
	}
}
