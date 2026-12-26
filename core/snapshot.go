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
	OwnerName       string       `json:"owner_name,omitempty"`
	OwnerPlayerID   string       `json:"owner_player_id,omitempty"`
	FromBunkerID    int          `json:"from_bunker_id,omitempty"`
	Alive           bool         `json:"alive"`
	Deaths          int          `json:"deaths"`
	Respawns        int          `json:"respawns"`
	RespawnTicks    int          `json:"respawn_ticks,omitempty"`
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
	ID            int          `json:"id"`
	Material      string       `json:"material"`
	InFlight      bool         `json:"in_flight"`
	Rolling       bool         `json:"rolling,omitempty"`
	Pos           Vec3Snapshot `json:"pos"`
	Speed         Vec3Snapshot `json:"speed"`
	Radius        float64      `json:"radius"`
	BunkerOwnerID int          `json:"bunker_owner_id,omitempty"`
	IsMortar      bool         `json:"is_mortar,omitempty"`
	IsInterceptor bool         `json:"is_interceptor,omitempty"`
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

type AmmoPackSnapshot struct {
	ID     int          `json:"id"`
	Pos    Vec3Snapshot `json:"pos"`
	Radius float64      `json:"radius"`
}

type BunkerSegmentSnapshot struct {
	ID            string  `json:"id"`
	Kind          string  `json:"kind"` // wall, gate, baffle, roof, core
	MinX          float64 `json:"min_x"`
	MaxX          float64 `json:"max_x"`
	MinY          float64 `json:"min_y"`
	MaxY          float64 `json:"max_y"`
	MinZ          float64 `json:"min_z"`
	MaxZ          float64 `json:"max_z"`
	HP            int     `json:"hp"`
	MaxHP         int     `json:"max_hp"`
	Destroyed     bool    `json:"destroyed"`
	BlocksMove    bool    `json:"blocks_move"`
	GateOpen      bool    `json:"gate_open,omitempty"`
	GateOpenRatio float64 `json:"gate_open_ratio,omitempty"`
}

type BunkerTurretSnapshot struct {
	ID           string       `json:"id"`
	Kind         string       `json:"kind"` // mortar, autocannon, interceptor, laser
	Pos          Vec3Snapshot `json:"pos"`
	Radius       float64      `json:"radius"`
	AimDirection float64      `json:"aim_direction"`
	AimElevation float64      `json:"aim_elevation"`
	HP           int          `json:"hp"`
	MaxHP        int          `json:"max_hp"`
	Alive        bool         `json:"alive"`
}

type BunkerSnapshot struct {
	ID                  int                     `json:"id"`
	Name                string                  `json:"name"`
	Center              Vec3Snapshot            `json:"center"`
	HalfSize            float64                 `json:"half_size"`
	Destroyed           bool                    `json:"destroyed"`
	DestroyedBy         string                  `json:"destroyed_by,omitempty"`
	Captured            bool                    `json:"captured,omitempty"`
	OwnerName           string                  `json:"owner_name,omitempty"`
	OwnerPlayerID       string                  `json:"owner_player_id,omitempty"`
	DeployCooldownTicks int                     `json:"deploy_cooldown_ticks,omitempty"`
	RepairCooldownTicks int                     `json:"repair_cooldown_ticks,omitempty"`
	DamagedWalls        int                     `json:"damaged_walls,omitempty"`
	DamagedTurrets      int                     `json:"damaged_turrets,omitempty"`
	AliveAllies         int                     `json:"alive_allies,omitempty"`
	MaxAllies           int                     `json:"max_allies,omitempty"`
	CoreHP              int                     `json:"core_hp"`
	CoreMaxHP           int                     `json:"core_max_hp"`
	Segments            []BunkerSegmentSnapshot `json:"segments"`
	Turrets             []BunkerTurretSnapshot  `json:"turrets"`
}

type MortarWarningSnapshot struct {
	ID     int          `json:"id"`
	Pos    Vec3Snapshot `json:"pos"`
	Radius float64      `json:"radius"`
	TTL    int          `json:"ttl"`
}

type LaserBeamSnapshot struct {
	BunkerID      int          `json:"bunker_id"`
	TurretID      string       `json:"turret_id"`
	OwnerPlayerID string       `json:"owner_player_id,omitempty"`
	Captured      bool         `json:"captured,omitempty"`
	From          Vec3Snapshot `json:"from"`
	To            Vec3Snapshot `json:"to"`
	TTL           int          `json:"ttl"`
}

type FrameSnapshot struct {
	Tick           int                     `json:"tick"`
	TickDT         float64                 `json:"tick_dt"`
	ArenaHalfSize  float64                 `json:"arena_half_size"`
	GameOver       bool                    `json:"game_over"`
	Winner         string                  `json:"winner,omitempty"`
	Wind           Vec3Snapshot            `json:"wind"`
	Terrain        *TerrainSnapshot        `json:"terrain,omitempty"`
	Catapults      []CatapultSnapshot      `json:"catapults"`
	Balls          []BallSnapshot          `json:"balls"`
	EnergyPacks    []EnergyPackSnapshot    `json:"energy_packs,omitempty"`
	AmmoPacks      []AmmoPackSnapshot      `json:"ammo_packs,omitempty"`
	Bunkers        []BunkerSnapshot        `json:"bunkers,omitempty"`
	MortarWarnings []MortarWarningSnapshot `json:"mortar_warnings,omitempty"`
	LaserBeams     []LaserBeamSnapshot     `json:"laser_beams,omitempty"`
	Events         []FrameEvent            `json:"events,omitempty"`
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
			OwnerName:       c.ownerName,
			OwnerPlayerID:   c.ownerPlayerID,
			FromBunkerID:    c.fromBunkerID,
			Alive:           c.alive,
			Deaths:          c.deaths,
			Respawns:        c.respawns,
			RespawnTicks:    c.respawnTicks,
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
			ID:            b.id,
			Material:      materialName(b.material),
			InFlight:      b.in_flight,
			Rolling:       b.rolling,
			Pos:           toVec3(b.pos),
			Speed:         toVec3(b.speed),
			Radius:        b.radius,
			BunkerOwnerID: b.bunkerOwnerID,
			IsMortar:      b.isMortar,
			IsInterceptor: b.isInterceptor,
		})
	}

	self.eventMu.Lock()
	evs := make([]FrameEvent, len(self.events))
	copy(evs, self.events)
	self.eventMu.Unlock()

	gameOver := self.IsGameOver()
	winner := ""
	if gameOver {
		winner = self.WinnerName()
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

	ammoPacks := make([]AmmoPackSnapshot, 0, len(self.ammoPacks))
	for _, p := range self.ammoPacks {
		if p == nil || p.consumed {
			continue
		}
		ammoPacks = append(ammoPacks, AmmoPackSnapshot{
			ID:     p.id,
			Pos:    toVec3(p.pos),
			Radius: p.radius,
		})
	}

	bunkers := make([]BunkerSnapshot, 0, len(self.bunkers))
	for _, b := range self.bunkers {
		if b == nil {
			continue
		}
		segs := make([]BunkerSegmentSnapshot, 0, len(b.Segments))
		coreHP, coreMaxHP := 0, 0
		damagedWalls := 0
		for _, s := range b.Segments {
			if s == nil {
				continue
			}
			if s.Kind == BunkerSegCore {
				coreHP = s.HP
				coreMaxHP = s.MaxHP
			} else if s.Destroyed || s.HP < s.MaxHP {
				damagedWalls++
			}
			segs = append(segs, BunkerSegmentSnapshot{
				ID:            s.ID,
				Kind:          string(s.Kind),
				MinX:          s.MinX,
				MaxX:          s.MaxX,
				MinY:          s.MinY,
				MaxY:          s.MaxY,
				MinZ:          s.MinZ,
				MaxZ:          s.MaxZ,
				HP:            s.HP,
				MaxHP:         s.MaxHP,
				Destroyed:     s.Destroyed,
				BlocksMove:    s.BlocksMove,
				GateOpen:      s.GateOpen,
				GateOpenRatio: s.GateOpenRatio,
			})
		}
		turrets := make([]BunkerTurretSnapshot, 0, len(b.Turrets))
		damagedTurrets := 0
		for _, t := range b.Turrets {
			if t == nil {
				continue
			}
			if !t.Alive || t.HP < t.MaxHP {
				damagedTurrets++
			}
			turrets = append(turrets, BunkerTurretSnapshot{
				ID:           t.ID,
				Kind:         string(t.Kind),
				Pos:          toVec3(t.Pos),
				Radius:       t.Radius,
				AimDirection: t.AimDirection,
				AimElevation: t.AimElevation,
				HP:           t.HP,
				MaxHP:        t.MaxHP,
				Alive:        t.Alive,
			})
		}
		bunkers = append(bunkers, BunkerSnapshot{
			ID:                  b.ID,
			Name:                b.Name,
			Center:              toVec3(b.Center),
			HalfSize:            b.HalfSize,
			Destroyed:           b.Destroyed,
			DestroyedBy:         b.DestroyedBy,
			Captured:            b.Captured,
			OwnerName:           b.OwnerName,
			OwnerPlayerID:       b.OwnerPlayerID,
			DeployCooldownTicks: b.DeployCooldownRemain,
			RepairCooldownTicks: b.RepairCooldownRemain,
			DamagedWalls:        damagedWalls,
			DamagedTurrets:      damagedTurrets,
			AliveAllies:         self.CountAliveAlliesForBunker(b.ID),
			MaxAllies:           BunkerMaxAlliesPerBunker,
			CoreHP:              coreHP,
			CoreMaxHP:           coreMaxHP,
			Segments:            segs,
			Turrets:             turrets,
		})
	}

	warnings := make([]MortarWarningSnapshot, 0, len(self.mortarWarnings))
	for _, w := range self.mortarWarnings {
		if w == nil || w.TTL <= 0 {
			continue
		}
		warnings = append(warnings, MortarWarningSnapshot{
			ID:     w.ID,
			Pos:    toVec3(w.Pos),
			Radius: w.Radius,
			TTL:    w.TTL,
		})
	}

	beams := make([]LaserBeamSnapshot, 0, len(self.bunkerLaserBeams))
	for _, beam := range self.bunkerLaserBeams {
		if beam == nil || beam.TTL <= 0 {
			continue
		}
		beams = append(beams, LaserBeamSnapshot{
			BunkerID:      beam.BunkerID,
			TurretID:      beam.TurretID,
			OwnerPlayerID: beam.OwnerPlayerID,
			Captured:      beam.Captured,
			From:          toVec3(beam.From),
			To:            toVec3(beam.To),
			TTL:           beam.TTL,
		})
	}

	var terrainSnap *TerrainSnapshot
	if self.tick == 0 && self.terrain != nil {
		terrainSnap = self.terrain.SampleGrid(self.halfSize, TerrainGridSize)
	}

	return FrameSnapshot{
		Tick:           self.tick,
		TickDT:         TickDT,
		ArenaHalfSize:  self.halfSize,
		GameOver:       gameOver,
		Winner:         winner,
		Wind:           toVec3(self.wind),
		Terrain:        terrainSnap,
		Catapults:      catas,
		Balls:          balls,
		EnergyPacks:    packs,
		AmmoPacks:      ammoPacks,
		Bunkers:        bunkers,
		MortarWarnings: warnings,
		LaserBeams:     beams,
		Events:         evs,
	}
}
