package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Brawler aggressively closes distance and fires flat, high-velocity direct shots.
type Brawler struct {
	sdk.BaseBot
}

func NewBrawler(name string) *Brawler {
	return &Brawler{BaseBot: sdk.NewBaseBot(name)}
}

func (b *Brawler) Start(commandChan chan ui.Command) {
	b.Bind(commandChan)
	orbitSign := 1.0

	for !b.IsStopped() {
		energy, life := b.GetState()
		if b.IsStopped() || life <= 0 {
			return
		}

		if life < 40 && energy >= 55 {
			b.Repair(15)
		}

		loaded := sdk.EnsureLoaded(&b.BaseBot, ui.Plumbum)
		if !loaded {
			if b.PickUp(ui.Plumbum, 2) == 0 {
				b.PickUp(ui.Stone, 2)
			}
		}

		pos := b.GetPosition()
		dir := b.GetDirection()
		pills, enemies, packs := b.ScanAll(0, 360, 180)
		if b.IsStopped() {
			return
		}

		if energy <= 42 && sdk.SeekEnergyPack(&b.BaseBot, pos, dir, packs, 85) {
			continue
		}

		if !loaded && sdk.ForageGroundAmmo(&b.BaseBot, pos, dir, pills, 90) {
			continue
		}

		target, dist := sdk.ClosestEnemy(pos, enemies)
		if target == nil {
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{}, 60)
			b.Run(lf, rf)
			continue
		}

		// Charge aggressively until within 24m, then circle-strafe at close range
		if dist > 24.0 {
			lf, rf := sdk.SteerTowards(pos, dir, target.Pos, 95)
			b.Run(lf, rf)
		} else {
			toEnemy := sdk.Bearing(pos, target.Pos)
			tangent := sdk.NormalizeAngle(toEnemy + 80.0*orbitSign)
			rad := tangent * math.Pi / 180.0
			orbitPt := ui.Vector{X: pos.X + 18*math.Cos(rad), Y: pos.Y + 18*math.Sin(rad)}
			lf, rf := sdk.SteerTowards(pos, dir, orbitPt, 75)
			b.Run(lf, rf)
		}

		if b.IsLoaded() && energy >= 25 {
			preferredElev := 38.0
			if dist < 35.0 {
				// Flat low-angle fast shot at close range
				preferredElev = 24.0
			}
			vel := sdk.SlingVelocity(target)
			bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, preferredElev)
			if ok && b.Aim(bearing, elev) {
				b.Fire(speed)
			}
		}
	}
}
