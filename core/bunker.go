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
	ID         string
	Kind       BunkerSegmentKind
	MinX, MaxX float64
	MinY, MaxY float64
	MinZ, MaxZ float64
	HP         int
	MaxHP      int
	Destroyed  bool
	BlocksMove bool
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
	ID          int
	Name        string
	Center      ui.Vector // X, Y, BaseZ
	HalfSize    float64
	Destroyed   bool
	DestroyedBy string
	Segments    []*BunkerSegment
	Turrets     []*BunkerTurret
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
	BunkerID int
	TurretID string
	From     ui.Vector
	To       ui.Vector
	TTL      int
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
		offX := math.Min(115.0, self.halfSize*0.44)
		offY := math.Min(88.0, self.halfSize*0.34)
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
