package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Scavenger is an attrition-survival specialist: evades threats at high speed, stays out of
// early crossfire, actively harvests map energy packs and intact ground ammo (especially
// plumbum), repairs frequently, and outlasts aggressive bots in long battles.
type Scavenger struct {
	sdk.BaseBot
}

func NewScavenger(name string) *Scavenger {
	return &Scavenger{BaseBot: sdk.NewBaseBot(name)}
}

func findSafeGroundAmmo(pos ui.Vector, pills []*ui.Pill, enemies []*ui.Sling) (*ui.Pill, float64) {
	var best *ui.Pill
	bestScore := math.Inf(1)
	bestDist := 0.0

	for _, p := range pills {
		if p == nil || p.Is_carried {
			continue
		}
		sp := math.Sqrt(p.Speed.X*p.Speed.X + p.Speed.Y*p.Speed.Y + p.Speed.Z*p.Speed.Z)
		if sp > 0.5 {
			continue
		}
		d := sdk.Dist2D(pos, p.Pos)
		score := d
		if p.Material == ui.Plumbum {
			score *= 0.72
		}
		// Penalize ammo sitting right next to an enemy
		for _, e := range enemies {
			if e != nil {
				ed := sdk.Dist2D(p.Pos, e.Pos)
				if ed < 32.0 {
					score += (32.0 - ed) * 2.5
				}
			}
		}
		if score < bestScore {
			bestScore = score
			bestDist = d
			best = p
		}
	}
	return best, bestDist
}

func (sc *Scavenger) Start(commandChan chan ui.Command) {
	sc.Bind(commandChan)
	step := 0
	evadeHold := 0
	var evadeGoal ui.Vector
	var unstuck sdk.WallUnstuck

	for !sc.IsStopped() {
		step++
		energy, life := sc.GetState()
		if sc.IsStopped() || life <= 0 {
			return
		}

		pos := sc.GetPosition()
		dir := sc.GetDirection()
		pills, enemies, packs, bunkerTargets := sc.ScanFull(0, 360, 280)
		if sc.IsStopped() {
			return
		}

		// 1. Evade incoming shells at high speed
		threat, impact, _ := sdk.FindIncomingThreat(pos, pills, 13.5, 4.0)
		if threat != nil {
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 2
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 195)
			sc.Run(lf, rf)
			continue
		}
		if lf, rf, stuck := unstuck.Check(pos, dir, 185); stuck {
			sc.Run(lf, rf)
			continue
		}

		// 2. Keep HP topped up for attrition survival
		if life < 115 && energy >= 60 {
			sc.Repair(18)
			energy, life = sc.GetState()
			if sc.IsStopped() || life <= 0 {
				return
			}
		}

		// 3. Actively grab energy packs when below 60 energy
		if energy <= 60 && sdk.SeekEnergyPack(&sc.BaseBot, pos, dir, packs, 185) {
			continue
		}

		// 4. Disengage from close brawls or crossfire
		closest, closestDist := sdk.ClosestEnemy(pos, enemies)
		if closest != nil && (life < 85 || sdk.IsUnderCrossfire(pos, enemies, 72.0) || closestDist < 52.0) {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 190)
			sc.Run(lf, rf)
			continue
		}

		nPb, nSt := sc.GetCartridge()
		totalAmmo := nPb + nSt
		if sc.IsLoaded() {
			totalAmmo++
		}

		// 5. Proactively forage safe ground ammo when running low
		if totalAmmo <= 4 {
			ammo, ammoDist := findSafeGroundAmmo(pos, pills, enemies)
			if ammo != nil {
				if ammoDist <= 4.8 {
					sc.Run(0, 0)
					sc.PickUp(ammo.Material, 3)
				} else {
					cruise := 180.0
					if ammoDist < 12.0 {
						cruise = 65.0
					}
					lf, rf := sdk.SteerTowards(pos, dir, ammo.Pos, cruise)
					sc.Run(lf, rf)
					continue
				}
			}
		}

		sdk.EnsureLoaded(&sc.BaseBot, ui.Plumbum)

		target, dist := sdk.PickOpportunisticTarget(pos, enemies, 55.0, 115.0)
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if bunkerTarget != nil && (target == nil || (dist > 55.0 && bunkerDist+12.0 < dist)) {
			if sdk.EngageBunkerTarget(&sc.BaseBot, pos, dir, energy, bunkerTargets, 175) {
				continue
			}
		}
		if target != nil {
			// Stay mobile at mid-long range
			toTarget := sdk.Bearing(pos, target.Pos)
			orbitSign := 1.0
			if (step/5)%2 == 0 {
				orbitSign = -1.0
			}
			orbitAng := sdk.NormalizeAngle(toTarget + 86.0*orbitSign)
			rad := orbitAng * math.Pi / 180.0
			orbitPt := ui.Vector{
				X: pos.X + 28.0*math.Cos(rad),
				Y: pos.Y + 28.0*math.Sin(rad),
			}
			if math.Abs(orbitPt.X) > 135.0 || math.Abs(orbitPt.Y) > 135.0 {
				orbitPt = sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			}
			lf, rf := sdk.SteerTowards(pos, dir, orbitPt, 165)
			sc.Run(lf, rf)

			if sc.IsLoaded() && energy >= 48 && dist <= 115.0 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 44.0)
				if ok && sc.Aim(bearing, elev) {
					sc.Fire(speed)
				}
			}
		} else {
			lf, rf := sdk.SteerTowards(pos, dir, sdk.PatrolPoint(pos, step), 155)
			sc.Run(lf, rf)
		}
	}
}
