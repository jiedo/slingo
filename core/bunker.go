package core

import (
	"fmt"
	"math"

	"slingo/ui"
)

type BunkerSegmentKind string

const (
	BunkerSegWall   BunkerSegmentKind = "wall"
	BunkerSegGate   BunkerSegmentKind = "gate"
	BunkerSegBaffle BunkerSegmentKind = "baffle"
	BunkerSegRoof   BunkerSegmentKind = "roof"
	BunkerSegCore   BunkerSegmentKind = "core"
)

type BunkerTurretKind string

const (
	TurretMortar      BunkerTurretKind = "mortar"
	TurretAutocannon  BunkerTurretKind = "autocannon"
	TurretInterceptor BunkerTurretKind = "interceptor"
	TurretLaser       BunkerTurretKind = "laser"
)

// BunkerSegment is an axis-aligned 3D structural box belonging to a bunker fortress.
type BunkerSegment struct {
	ID            string
	Kind          BunkerSegmentKind
	MinX, MaxX    float64
	MinY, MaxY    float64
	MinZ, MaxZ    float64
	HP            int
	MaxHP         int
	Destroyed     bool
	BlocksMove    bool
	GateOpen      bool    // true when an allied vehicle is approaching this captured blast gate
	GateOpenRatio float64 // [0, 1] smooth hydraulic lift progress for 3D rendering
}

func (s *BunkerSegment) Center() ui.Vector {
	return ui.Vector{
		X: (s.MinX + s.MaxX) * 0.5,
		Y: (s.MinY + s.MaxY) * 0.5,
		Z: (s.MinZ + s.MaxZ) * 0.5,
	}
}

func (s *BunkerSegment) HalfExtents() ui.Vector {
	return ui.Vector{
		X: (s.MaxX - s.MinX) * 0.5,
		Y: (s.MaxY - s.MinY) * 0.5,
		Z: (s.MaxZ - s.MinZ) * 0.5,
	}
}

// BunkerTurret is an automated defensive weapon emplacement on or inside a bunker.
type BunkerTurret struct {
	ID             string
	Kind           BunkerTurretKind
	Pos            ui.Vector
	Radius         float64
	AimDirection   float64 // degrees [0, 360)
	AimElevation   float64 // degrees
	HP             int
	MaxHP          int
	Alive          bool
	RangeMin       float64
	RangeMax       float64
	CooldownTicks  int
	CooldownRemain int
	BurstRemain    int
	BurstTarget    ui.Vector
}

// Bunker represents a fortified multi-layered compound with destructible walls,
// breachable blast gates, interior cover, an overhead core canopy, a central reactor core,
// and multiple automated weapon systems.
type Bunker struct {
	ID                   int
	Name                 string
	Center               ui.Vector // X, Y, BaseZ
	HalfSize             float64
	Destroyed            bool
	DestroyedBy          string
	Captured             bool
	OwnerName            string
	OwnerPlayerID        string
	CaptureCount         int
	DeployCooldownRemain int
	RepairCooldownRemain int
	Segments             []*BunkerSegment
	Turrets              []*BunkerTurret
}

// FactionKey returns the owning faction key for a captured bunker, or "" if hostile/neutral.
func (b *Bunker) FactionKey() string {
	if b == nil || !b.Captured {
		return ""
	}
	if b.OwnerPlayerID != "" {
		return "player:" + b.OwnerPlayerID
	}
	if b.OwnerName != "" {
		return "bot:" + b.OwnerName
	}
	return ""
}

// IsAlliedWith reports whether the given catapult belongs to the same faction as this captured bunker.
func (b *Bunker) IsAlliedWith(c *Catapult) bool {
	if b == nil || !b.Captured || c == nil {
		return false
	}
	bk := b.FactionKey()
	return bk != "" && bk == c.FactionKey()
}

// IsAlliedWithPlayer reports whether this captured bunker is owned by the specified human playerID.
func (b *Bunker) IsAlliedWithPlayer(playerID string) bool {
	if b == nil || !b.Captured || playerID == "" {
		return false
	}
	return b.OwnerPlayerID == playerID
}

// MortarWarning marks the predicted impact zone of an in-flight bunker mortar shell.
type MortarWarning struct {
	ID       int
	BunkerID int
	BallID   int
	Pos      ui.Vector
	Radius   float64
	TTL      int
}

// BunkerLaserBeam represents a short-lived visual laser shot from an inner defense laser turret.
type BunkerLaserBeam struct {
	BunkerID      int
	TurretID      string
	OwnerPlayerID string
	Captured      bool
	From          ui.Vector
	To            ui.Vector
	TTL           int
}

// ConfigureBunkers generates 0, 1, or 2 fortified bunkers on the arena, levels their terrain pads,
// and removes any overlapping lava/water pools.
func (self *Ground) ConfigureBunkers(count int) {
	self.bunkers = self.bunkers[:0]
	self.mortarWarnings = self.mortarWarnings[:0]
	self.bunkerLaserBeams = self.bunkerLaserBeams[:0]

	if count <= 0 {
		return
	}
	if count > MaxBunkerCount {
		count = MaxBunkerCount
	}

	type placement struct {
		name     string
		cx, cy   float64
		halfSize float64
		coreHP   int
	}

	var specs []placement
	if count == 1 {
		hs := BunkerSingleHalfSize
		if self.halfSize > 0 && hs > self.halfSize*0.24 {
			hs = self.halfSize * 0.24
		}
		specs = []placement{
			{
				name:     "Citadel-Alpha",
				cx:       0,
				cy:       0,
				halfSize: hs,
				coreHP:   BunkerCoreHP,
			},
		}
	} else {
		hs := BunkerDualHalfSize
		if self.halfSize > 0 && hs > self.halfSize*0.20 {
			hs = self.halfSize * 0.20
		}
		offX := math.Min(190.0, self.halfSize*0.36)
		offY := math.Min(145.0, self.halfSize*0.28)
		specs = []placement{
			{
				name:     "Citadel-Alpha",
				cx:       -offX,
				cy:       -offY,
				halfSize: hs,
				coreHP:   int(float64(BunkerCoreHP) * 0.8),
			},
			{
				name:     "Citadel-Beta",
				cx:       offX,
				cy:       offY,
				halfSize: hs,
				coreHP:   int(float64(BunkerCoreHP) * 0.8),
			},
		}
	}

	for i, sp := range specs {
		baseZ := 0.0
		if self.terrain != nil {
			baseZ = self.terrain.AddBunkerPad(sp.cx, sp.cy, sp.halfSize+4.0, BunkerPadBlendMargin)
		}
		bunker := buildBunkerFortress(i+1, sp.name, sp.cx, sp.cy, baseZ, sp.halfSize, sp.coreHP)
		self.bunkers = append(self.bunkers, bunker)
	}
}

func buildBunkerFortress(id int, name string, cx, cy, baseZ, hs float64, coreHP int) *Bunker {
	b := &Bunker{
		ID:       id,
		Name:     name,
		Center:   ui.Vector{X: cx, Y: cy, Z: baseZ},
		HalfSize: hs,
		Segments: make([]*BunkerSegment, 0, 24),
		Turrets:  make([]*BunkerTurret, 0, 8),
	}

	t := BunkerWallThickness
	wh := BunkerWallHeight
	gh := BunkerGateHeight
	gwHalf := BunkerGateWidth * 0.5
	segIdx := 0

	addSeg := func(kind BunkerSegmentKind, minX, maxX, minY, maxY, minZ, maxZ float64, hp int, blocksMove bool) {
		segIdx++
		b.Segments = append(b.Segments, &BunkerSegment{
			ID:         fmt.Sprintf("b%d-%s-%d", id, kind, segIdx),
			Kind:       kind,
			MinX:       cx + minX,
			MaxX:       cx + maxX,
			MinY:       cy + minY,
			MaxY:       cy + maxY,
			MinZ:       baseZ + minZ,
			MaxZ:       baseZ + maxZ,
			HP:         hp,
			MaxHP:      hp,
			BlocksMove: blocksMove,
		})
	}

	// 1. North & South outer walls (each split into 3 breachable sections)
	spanX := 2.0 * hs
	partX := spanX / 3.0
	for i := 0; i < 3; i++ {
		x0 := -hs + float64(i)*partX
		x1 := x0 + partX
		// North (+Y)
		addSeg(BunkerSegWall, x0, x1, hs-t, hs, 0, wh, BunkerWallHP, true)
		// South (-Y)
		addSeg(BunkerSegWall, x0, x1, -hs, -hs+t, 0, wh, BunkerWallHP, true)
	}

	// 2. East (+X) & West (-X) outer walls with wide breachable Blast Gates in the middle
	// East side
	addSeg(BunkerSegWall, hs-t, hs, gwHalf, hs-t, 0, wh, BunkerWallHP, true)
	addSeg(BunkerSegGate, hs-3.0, hs, -gwHalf, gwHalf, 0, gh, BunkerGateHP, true)
	addSeg(BunkerSegWall, hs-t, hs, -hs+t, -gwHalf, 0, wh, BunkerWallHP, true)

	// West side
	addSeg(BunkerSegWall, -hs, -hs+t, gwHalf, hs-t, 0, wh, BunkerWallHP, true)
	addSeg(BunkerSegGate, -hs, -hs+3.0, -gwHalf, gwHalf, 0, gh, BunkerGateHP, true)
	addSeg(BunkerSegWall, -hs, -hs+t, -hs+t, -gwHalf, 0, wh, BunkerWallHP, true)

	// 3. Interior cover baffles: block direct sniping from outside the gate straight to the core,
	// while leaving wide ~14-24m flanking lanes on north and south sides for tanks to drive around.
	baffleX := hs * 0.56
	addSeg(BunkerSegBaffle, baffleX-1.5, baffleX+1.5, -7.0, 7.0, 0, 5.5, BunkerBaffleHP, true)
	addSeg(BunkerSegBaffle, -baffleX-1.5, -baffleX+1.5, -7.0, 7.0, 0, 5.5, BunkerBaffleHP, true)

	// North & south interior cover walls
	baffleY := hs * 0.60
	addSeg(BunkerSegBaffle, -5.0, 5.0, baffleY-1.4, baffleY+1.4, 0, 4.8, BunkerBaffleHP, true)
	addSeg(BunkerSegBaffle, -5.0, 5.0, -baffleY-1.4, -baffleY+1.4, 0, 4.8, BunkerBaffleHP, true)

	// 4. Overhead armored roof canopy over the central reactor chamber + 4 slim support pillars.
	// Vehicles drive freely underneath (roof starts at Z = BunkerRoofHeight = 8.8m),
	// while high-arc outside shells are blocked from sniping the core.
	roofHalf := math.Min(15.5, hs*0.40)
	pillarHalf := 1.25
	pillarOff := roofHalf - pillarHalf
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			px := sx * pillarOff
			py := sy * pillarOff
			addSeg(BunkerSegBaffle, px-pillarHalf, px+pillarHalf, py-pillarHalf, py+pillarHalf, 0, BunkerRoofHeight, BunkerWallHP, true)
		}
	}
	addSeg(BunkerSegRoof, -roofHalf, roofHalf, -roofHalf, roofHalf, BunkerRoofHeight, BunkerRoofHeight+BunkerRoofThickness, BunkerRoofHP, false)

	// 5. Central Reactor Core
	coreHalf := 3.5
	addSeg(BunkerSegCore, -coreHalf, coreHalf, -coreHalf, coreHalf, 0, 6.5, coreHP, true)

	// 6. Automated Defense Turrets (4 distinct weapon classes, 8 turrets per bunker)
	turretIdx := 0
	addTurret := func(kind BunkerTurretKind, dx, dy, dz, aimDir, rMin, rMax float64, cooldown, hp int) {
		turretIdx++
		b.Turrets = append(b.Turrets, &BunkerTurret{
			ID:             fmt.Sprintf("b%d-%s-%d", id, kind, turretIdx),
			Kind:           kind,
			Pos:            ui.Vector{X: cx + dx, Y: cy + dy, Z: baseZ + dz},
			Radius:         2.2,
			AimDirection:   normalizeAngle(aimDir),
			AimElevation:   20,
			HP:             hp,
			MaxHP:          hp,
			Alive:          true,
			RangeMin:       rMin,
			RangeMax:       rMax,
			CooldownTicks:  cooldown,
			CooldownRemain: 8 + (turretIdx*5)%15, // stagger initial salvos
		})
	}

	bastionOff := hs - t*0.5
	// 2x Heavy Mortars on NW and SE bastions (long-range parabolic bombardment)
	addTurret(TurretMortar, -bastionOff, bastionOff, wh+0.6, 135, BunkerMortarRangeMin, BunkerMortarRangeMax, BunkerMortarCooldownTicks, BunkerTurretHP+20)
	addTurret(TurretMortar, bastionOff, -bastionOff, wh+0.6, 315, BunkerMortarRangeMin, BunkerMortarRangeMax, BunkerMortarCooldownTicks, BunkerTurretHP+20)

	// 2x Rapid Autocannons flanking the East and West blast gates (medium-range suppression)
	addTurret(TurretAutocannon, bastionOff, gwHalf+3.0, wh+0.4, 0, 8.0, BunkerAutoRangeMax, BunkerAutoCooldownTicks, BunkerTurretHP)
	addTurret(TurretAutocannon, -bastionOff, -gwHalf-3.0, wh+0.4, 180, 8.0, BunkerAutoRangeMax, BunkerAutoCooldownTicks, BunkerTurretHP)

	// 2x Point-Defense Interceptors atop the central roof (shoot down incoming artillery shells)
	roofTurretOff := roofHalf - 2.5
	addTurret(TurretInterceptor, -roofTurretOff, roofTurretOff, BunkerRoofHeight+BunkerRoofThickness+0.4, 90, 12.0, BunkerInterceptorRangeMax, BunkerInterceptorCooldown, BunkerTurretHP)
	addTurret(TurretInterceptor, roofTurretOff, -roofTurretOff, BunkerRoofHeight+BunkerRoofThickness+0.4, 270, 12.0, BunkerInterceptorRangeMax, BunkerInterceptorCooldown, BunkerTurretHP)

	// 2x Inner Defense Lasers inside the core chamber (high-precision CQB defense)
	laserOff := roofHalf - 4.5
	addTurret(TurretLaser, laserOff, laserOff, 3.0, 45, 4.0, BunkerLaserRangeMax, BunkerLaserCooldownTicks, BunkerTurretHP)
	addTurret(TurretLaser, -laserOff, -laserOff, 3.0, 225, 4.0, BunkerLaserRangeMax, BunkerLaserCooldownTicks, BunkerTurretHP)

	return b
}

// Bunkers returns the current slice of bunkers on the arena.
func (self *Ground) Bunkers() []*Bunker {
	return self.bunkers
}

// IsPointInsideAnyBunker reports whether (x, y) lies inside any bunker's outer footprint (with margin).
func (self *Ground) IsPointInsideAnyBunker(x, y, margin float64) bool {
	for _, b := range self.bunkers {
		if b == nil {
			continue
		}
		limit := b.HalfSize + margin
		if math.Abs(x-b.Center.X) <= limit && math.Abs(y-b.Center.Y) <= limit {
			return true
		}
	}
	return false
}

// CoreSegment returns the core segment of a bunker, or nil if missing.
func (b *Bunker) CoreSegment() *BunkerSegment {
	if b == nil {
		return nil
	}
	for _, s := range b.Segments {
		if s != nil && s.Kind == BunkerSegCore {
			return s
		}
	}
	return nil
}

// BunkerByID finds a bunker by its numeric ID.
func (self *Ground) BunkerByID(id int) *Bunker {
	if id <= 0 {
		return nil
	}
	for _, b := range self.bunkers {
		if b != nil && b.ID == id {
			return b
		}
	}
	return nil
}

// CountAliveAlliesForBunker returns the number of currently alive allied catapults deployed from bunkerID.
func (self *Ground) CountAliveAlliesForBunker(bunkerID int) int {
	if bunkerID <= 0 {
		return 0
	}
	self.cataMu.RLock()
	catas := make([]*Catapult, len(self.catapults))
	copy(catas, self.catapults)
	self.cataMu.RUnlock()

	count := 0
	for _, c := range catas {
		if c == nil || !c.IsAlive() {
			continue
		}
		c.mu.RLock()
		match := c.fromBunkerID == bunkerID
		c.mu.RUnlock()
		if match {
			count++
		}
	}
	return count
}

// ChooseBunkerDeployPos picks a clear exterior launch apron well outside the bunker's outer walls
// (12m beyond HalfSize) on the side closest to the nearest enemy, facing outward so deployed allied
// vehicles immediately have an unobstructed path into battle instead of colliding with bunker walls.
func (self *Ground) ChooseBunkerDeployPos(b *Bunker) (ui.Vector, float64) {
	if b == nil {
		return self.chooseSafeSpawnPos(), 0
	}

	self.cataMu.RLock()
	catas := make([]*Catapult, len(self.catapults))
	copy(catas, self.catapults)
	self.cataMu.RUnlock()

	// Find direction from bunker center toward the nearest hostile catapult or opposing bunker
	hasEnemyDir := false
	enemyAngle := 0.0
	bestEnemyDist := math.Inf(1)
	bKey := b.FactionKey()

	for _, c := range catas {
		if c == nil || !c.IsAlive() {
			continue
		}
		if b.IsAlliedWith(c) {
			continue
		}
		c.mu.RLock()
		cPos := c.pos
		c.mu.RUnlock()
		d := math.Hypot(cPos.X-b.Center.X, cPos.Y-b.Center.Y)
		if d < bestEnemyDist {
			bestEnemyDist = d
			enemyAngle = normalizeAngle(math.Atan2(cPos.Y-b.Center.Y, cPos.X-b.Center.X) * 180.0 / math.Pi)
			hasEnemyDir = true
		}
	}
	if !hasEnemyDir {
		for _, other := range self.bunkers {
			if other == nil || other == b || other.Destroyed {
				continue
			}
			if other.Captured && bKey != "" && other.FactionKey() == bKey {
				continue
			}
			d := math.Hypot(other.Center.X-b.Center.X, other.Center.Y-b.Center.Y)
			if d < bestEnemyDist {
				bestEnemyDist = d
				enemyAngle = normalizeAngle(math.Atan2(other.Center.Y-b.Center.Y, other.Center.X-b.Center.X) * 180.0 / math.Pi)
				hasEnemyDir = true
			}
		}
	}

	// Build 12 exterior launch slots well outside all perimeter walls & corner bastions (hs + 12.0m)
	type candidate struct {
		pos    ui.Vector
		facing float64
		score  float64
	}
	clearR := b.HalfSize + 12.0
	angles := []float64{0, 180, 90, 270, 35, 325, 145, 215, 55, 125, 235, 305}
	cands := make([]candidate, 0, len(angles))
	for _, ang := range angles {
		rad := ang * math.Pi / 180.0
		// Square-perimeter projection so cardinal & diagonal slots are always >= 12m outside the wall
		cosA := math.Cos(rad)
		sinA := math.Sin(rad)
		maxComp := math.Max(math.Abs(cosA), math.Abs(sinA))
		scale := clearR / math.Max(0.5, maxComp)
		px := clampFloat(b.Center.X+cosA*scale, -self.halfSize+8, self.halfSize-8)
		py := clampFloat(b.Center.Y+sinA*scale, -self.halfSize+8, self.halfSize-8)
		score := 0.0
		if hasEnemyDir {
			// Smaller angular difference to enemy = higher priority (lower score)
			score = shortestAngleDiff(ang, enemyAngle)
		}
		cands = append(cands, candidate{
			pos:    ui.Vector{X: px, Y: py},
			facing: normalizeAngle(ang),
			score:  score,
		})
	}

	// Pick the best-aligned candidate that is clear of other bunkers, obstacles, and alive vehicles
	best := cands[0]
	bestRank := math.Inf(1)
	for _, cand := range cands {
		px, py := cand.pos.X, cand.pos.Y
		if self.IsPointInsideAnyBunker(px, py, 5.0) {
			continue
		}
		if self.terrain != nil && self.terrain.ObstacleAt(px, py) != nil {
			continue
		}
		minD := 1e9
		for _, c := range catas {
			if c == nil || !c.IsAlive() {
				continue
			}
			c.mu.RLock()
			d := math.Hypot(px-c.pos.X, py-c.pos.Y)
			c.mu.RUnlock()
			if d < minD {
				minD = d
			}
		}
		rank := cand.score
		if minD < CatapultRadius*2.6 {
			rank += 400.0 - minD*20.0
		}
		if rank < bestRank {
			bestRank = rank
			best = cand
		}
	}
	best.pos.Z = self.HeightAt(best.pos.X, best.pos.Y)
	return best.pos, best.facing
}

// RepairBunker performs a bunker command console repair action ("walls", "turrets", or "core")
// on a captured bunker owned by playerID.
func (self *Ground) RepairBunker(bunkerID int, playerID, kind string) (int, string, error) {
	b := self.BunkerByID(bunkerID)
	if b == nil || b.Destroyed || !b.Captured || !b.IsAlliedWithPlayer(playerID) {
		return 0, "", fmt.Errorf("尚未占领该地堡")
	}
	if b.RepairCooldownRemain > 0 {
		return 0, "", fmt.Errorf("维修系统冷却中，还需 %.1f 秒", float64(b.RepairCooldownRemain)*TickDT)
	}

	repaired := 0
	var msg string
	switch kind {
	case "walls":
		for _, seg := range b.Segments {
			if seg == nil || seg.Kind == BunkerSegCore {
				continue
			}
			if seg.Destroyed || seg.HP < seg.MaxHP {
				seg.Destroyed = false
				seg.HP = seg.MaxHP
				repaired++
			}
		}
		if repaired == 0 {
			return 0, "城墙与城门均已完好，无需修复", nil
		}
		msg = fmt.Sprintf("已修复 %d 处城墙与城门！", repaired)
	case "turrets":
		for i, tur := range b.Turrets {
			if tur == nil {
				continue
			}
			if !tur.Alive || tur.HP < tur.MaxHP {
				tur.Alive = true
				tur.HP = tur.MaxHP
				tur.BurstRemain = 0
				if tur.CooldownRemain > 12 {
					tur.CooldownRemain = 6 + (i*3)%10
				}
				repaired++
			}
		}
		if repaired == 0 {
			return 0, "全部大炮与炮塔均已满血，无需修复", nil
		}
		msg = fmt.Sprintf("已修复 %d 座大炮与防御炮塔！", repaired)
	case "core":
		coreSeg := b.CoreSegment()
		if coreSeg != nil && (coreSeg.Destroyed || coreSeg.HP < coreSeg.MaxHP) {
			coreSeg.Destroyed = false
			coreSeg.HP = coreSeg.MaxHP
			repaired++
		}
		// Also top up the owner's own tank HP & energy while docked at the core console
		self.cataMu.RLock()
		catas := make([]*Catapult, len(self.catapults))
		copy(catas, self.catapults)
		self.cataMu.RUnlock()
		for _, c := range catas {
			if c == nil || !c.IsAlive() {
				continue
			}
			c.mu.Lock()
			if c.playerID == playerID {
				if c.life < c.max_life || c.energy < c.capacity_energy {
					c.life += 45
					if c.life > c.max_life {
						c.life = c.max_life
					}
					c.energy += 35
					if c.energy > c.capacity_energy {
						c.energy = c.capacity_energy
					}
					repaired++
				}
			}
			c.mu.Unlock()
		}
		if repaired == 0 {
			return 0, "核心与战车均已满状态，无需充能", nil
		}
		msg = "核心护盾已充满，战车已补给修复！"
	default:
		return 0, "", fmt.Errorf("未知的修复类型: %s", kind)
	}

	b.RepairCooldownRemain = BunkerRepairCooldownTicks
	self.recordEvent(FrameEvent{
		Type:   "bunker_repair",
		Actor:  b.OwnerName,
		Target: b.Name,
		Pos:    toVec3(b.Center),
		Damage: repaired,
		Detail: kind,
	})
	return repaired, msg, nil
}
