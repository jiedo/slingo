package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Sniper prioritizes long-range survival: actively evades incoming shells, kites rapidly away
// from closing enemies, orbits at high speed instead of standing still, and picks off targets
// with 3D lead ballistics from safe standoff range.
type Sniper struct {
	sdk.BaseBot
}

func NewSniper(name string) *Sniper {
	return &Sniper{BaseBot: sdk.NewBaseBot(name)}
}

func (s *Sniper) Start(commandChan chan ui.Command) {
	s.Bind(commandChan)
	step := 0
	evadeHold := 0
	var evadeGoal ui.Vector
	var unstuck sdk.WallUnstuck

	for !s.IsStopped() {
		step++
		energy, life := s.GetState()
		if s.IsStopped() || life <= 0 {
			return
		}

		pos := s.GetPosition()
		dir := s.GetDirection()
		pills, enemies, packs, bunkerTargets := s.ScanFull(0, 360, 290)
		if s.IsStopped() {
			return
		}

		// 1. Evade incoming shells at full thrust
		threat, impact, _ := sdk.FindIncomingThreat(pos, pills, 13.5, 4.0)
		if threat != nil {
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 2
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 195)
			s.Run(lf, rf)
			continue
		}
		if lf, rf, stuck := unstuck.Check(pos, dir, 185); stuck {
			s.Run(lf, rf)
			continue
		}

		// 2. Repair early when damaged and energy allows
		if life < 105 && energy >= 60 {
			s.Repair(18)
			energy, life = s.GetState()
			if s.IsStopped() || life <= 0 {
				return
			}
		}

		// 3. Collect energy packs before running low
		if energy <= 50 && sdk.SeekEnergyPack(&s.BaseBot, pos, dir, packs, 180) {
			continue
		}

		loaded := sdk.EnsureLoaded(&s.BaseBot, ui.Plumbum)
		if !loaded {
			if s.PickUp(ui.Plumbum, 2) == 0 {
				s.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&s.BaseBot, pos, dir, pills, 175) {
			continue
		}

		closest, closestDist := sdk.ClosestEnemy(pos, enemies)
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if bunkerTarget != nil && (closest == nil || (closestDist > 60.0 && bunkerDist+12.0 < closestDist)) {
			if sdk.EngageBunkerTarget(&s.BaseBot, pos, dir, energy, bunkerTargets, 175) {
				continue
			}
		}
		if closest == nil {
			lf, rf := sdk.SteerTowards(pos, dir, sdk.PatrolPoint(pos, step), 155)
			s.Run(lf, rf)
			continue
		}

		// 4. Maintain safe sniper standoff [65m, 115m]; sprint away from close threats or crossfire
		if closestDist < 65.0 || sdk.IsUnderCrossfire(pos, enemies, 75.0) || life < 75 {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 190)
			s.Run(lf, rf)
		} else if closestDist > 115.0 {
			lf, rf := sdk.SteerTowards(pos, dir, closest.Pos, 165)
			s.Run(lf, rf)
		} else {
			// High-speed lateral strafing so enemies can't easily land return fire
			toEnemy := sdk.Bearing(pos, closest.Pos)
			strafeSign := 1.0
			if (step/5)%2 == 0 {
				strafeSign = -1.0
			}
			strafeAng := sdk.NormalizeAngle(toEnemy + 88.0*strafeSign)
			rad := strafeAng * math.Pi / 180.0
			strafePt := ui.Vector{
				X: pos.X + 28.0*math.Cos(rad),
				Y: pos.Y + 28.0*math.Sin(rad),
			}
			if math.Abs(strafePt.X) > 135.0 || math.Abs(strafePt.Y) > 135.0 {
				strafePt = sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			}
			lf, rf := sdk.SteerTowards(pos, dir, strafePt, 160)
			s.Run(lf, rf)
		}

		// Prefer weakened or mid-long range targets while keeping an evasion energy buffer
		target, _ := sdk.PickOpportunisticTarget(pos, enemies, 60.0, 125.0)
		if target != nil && s.IsLoaded() && energy >= 45 {
			vel := sdk.SlingVelocity(target)
			bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 42.0)
			if ok && s.Aim(bearing, elev) {
				s.Fire(speed)
			}
		}
	}
}
