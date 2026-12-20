package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Brawler aggressively closes distance at high speed and fires flat, high-velocity direct shots,
// while dodging lethal incoming shells and briefly disengaging to repair when critically damaged.
type Brawler struct {
	sdk.BaseBot
}

func NewBrawler(name string) *Brawler {
	return &Brawler{BaseBot: sdk.NewBaseBot(name)}
}

func (b *Brawler) Start(commandChan chan ui.Command) {
	b.Bind(commandChan)
	step := 0
	orbitSign := 1.0
	evadeHold := 0
	var evadeGoal ui.Vector

	for !b.IsStopped() {
		step++
		energy, life := b.GetState()
		if b.IsStopped() || life <= 0 {
			return
		}

		pos := b.GetPosition()
		dir := b.GetDirection()
		pills, enemies, packs, bunkerTargets := b.ScanFull(0, 360, 280)
		if b.IsStopped() {
			return
		}

		// 1. Dodge incoming direct threats even while charging
		threat, impact, _ := sdk.FindIncomingThreat(pos, pills, 11.5, 3.4)
		if threat != nil {
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 1
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 195)
			b.Run(lf, rf)
			continue
		}

		// 2. Tactical repair when critically low
		if life < 65 && energy >= 55 {
			b.Repair(18)
			energy, life = b.GetState()
			if b.IsStopped() || life <= 0 {
				return
			}
		}

		if energy <= 42 && sdk.SeekEnergyPack(&b.BaseBot, pos, dir, packs, 185) {
			continue
		}

		// Disengage briefly when critically hurt so it doesn't throw its life away
		if life < 50 && len(enemies) > 0 {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 195)
			b.Run(lf, rf)
			continue
		}

		loaded := sdk.EnsureLoaded(&b.BaseBot, ui.Plumbum)
		if !loaded {
			if b.PickUp(ui.Plumbum, 2) == 0 {
				b.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&b.BaseBot, pos, dir, pills, 185) {
			continue
		}

		target, dist := sdk.ClosestEnemy(pos, enemies)
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if target == nil && bunkerTarget != nil {
			if bunkerDist > 26.0 {
				lf, rf := sdk.SteerTowards(pos, dir, bunkerTarget.Pos, 185)
				b.Run(lf, rf)
			} else {
				b.Run(0, 0)
			}
			if b.IsLoaded() && energy >= 32 {
				prefElev := 26.0
				if bunkerTarget.Kind == "core" && bunkerDist < 36.0 {
					prefElev = 14.0
				}
				bearing, elev, speed, _, ok := sdk.SolveBallistic3D(pos, bunkerTarget.Pos, prefElev)
				if ok && b.Aim(bearing, elev) {
					b.Fire(speed)
				}
			}
			continue
		}
		if target == nil {
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{}, 165)
			b.Run(lf, rf)
			continue
		}

		// High-speed charge until within 28m, then fast close-range circle-strafe
		if dist > 28.0 {
			lf, rf := sdk.SteerTowards(pos, dir, target.Pos, 195)
			b.Run(lf, rf)
		} else {
			if step%8 == 0 {
				orbitSign = -orbitSign
			}
			toEnemy := sdk.Bearing(pos, target.Pos)
			tangent := sdk.NormalizeAngle(toEnemy + 82.0*orbitSign)
			rad := tangent * math.Pi / 180.0
			orbitPt := ui.Vector{X: pos.X + 24*math.Cos(rad), Y: pos.Y + 24*math.Sin(rad)}
			lf, rf := sdk.SteerTowards(pos, dir, orbitPt, 180)
			b.Run(lf, rf)
		}

		if b.IsLoaded() && energy >= 32 {
			preferredElev := 38.0
			if dist < 38.0 {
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
