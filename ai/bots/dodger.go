package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Dodger is a survival-first evasion specialist: commits to full-thrust perpendicular/reverse
// dodges against incoming shells, avoids crossfire, keeps energy reserves for mobility/repair,
// and weaves rapidly while taking safe counter-shots.
type Dodger struct {
	sdk.BaseBot
}

func NewDodger(name string) *Dodger {
	return &Dodger{BaseBot: sdk.NewBaseBot(name)}
}

func (d *Dodger) Start(commandChan chan ui.Command) {
	d.Bind(commandChan)
	step := 0
	evadeHold := 0
	var evadeGoal ui.Vector
	var unstuck sdk.WallUnstuck

	for !d.IsStopped() {
		step++
		energy, life := d.GetState()
		if d.IsStopped() || life <= 0 {
			return
		}

		pos := d.GetPosition()
		dir := d.GetDirection()
		pills, enemies, packs, bunkerTargets := d.ScanFull(0, 360, 280)
		if d.IsStopped() {
			return
		}

		// 1. Highest priority: committed full-thrust evasion away from incoming shell impact
		threat, impact, _ := sdk.FindIncomingThreat(pos, pills, 14.0, 4.0)
		if threat != nil {
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 2
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 200)
			d.Run(lf, rf)
			continue
		}
		if lf, rf, stuck := unstuck.Check(pos, dir, 190); stuck {
			d.Run(lf, rf)
			continue
		}

		// 2. Survival energy & HP maintenance
		if energy <= 52 && sdk.SeekEnergyPack(&d.BaseBot, pos, dir, packs, 185) {
			continue
		}

		if life < 115 && energy >= 60 {
			d.Repair(16)
			energy, life = d.GetState()
			if d.IsStopped() || life <= 0 {
				return
			}
		}

		// 3. Disengage from multi-enemy crossfire or dangerously close opponents
		closest, closestDist := sdk.ClosestEnemy(pos, enemies)
		if closest != nil && (life < 80 || sdk.IsUnderCrossfire(pos, enemies, 72.0) || closestDist < 42.0) {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 190)
			d.Run(lf, rf)
			continue
		}

		loaded := sdk.EnsureLoaded(&d.BaseBot, ui.Plumbum)
		if !loaded {
			if d.PickUp(ui.Plumbum, 2) == 0 {
				d.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&d.BaseBot, pos, dir, pills, 175) {
			continue
		}

		target, dist := sdk.PickOpportunisticTarget(pos, enemies, 48.0, 110.0)
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if bunkerTarget != nil && (target == nil || (dist > 55.0 && bunkerDist+12.0 < dist)) {
			if sdk.EngageBunkerTarget(&d.BaseBot, pos, dir, energy, bunkerTargets, 180) {
				continue
			}
		}
		if target != nil {
			// High-speed continuous S-curve weaving to defeat enemy lead prediction
			toTarget := sdk.Bearing(pos, target.Pos)
			weaveSign := 1.0
			if (step/4)%2 == 0 {
				weaveSign = -1.0
			}
			weaveAngle := sdk.NormalizeAngle(toTarget + 85.0*weaveSign)
			rad := weaveAngle * math.Pi / 180.0
			weavePt := ui.Vector{
				X: pos.X + 30.0*math.Cos(rad),
				Y: pos.Y + 30.0*math.Sin(rad),
			}
			if math.Abs(weavePt.X) > 135.0 || math.Abs(weavePt.Y) > 135.0 {
				weavePt = sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			}
			lf, rf := sdk.SteerTowards(pos, dir, weavePt, 175)
			d.Run(lf, rf)

			// Preserve energy reserve (>= 50) for dodging & repair
			if d.IsLoaded() && energy >= 52 && dist <= 115.0 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 43.0)
				if ok && d.Aim(bearing, elev) {
					d.Fire(speed)
				}
			}
		} else {
			lf, rf := sdk.SteerTowards(pos, dir, sdk.PatrolPoint(pos, step), 155)
			d.Run(lf, rf)
		}
	}
}
