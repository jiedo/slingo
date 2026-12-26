package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Interceptor is a defense-and-survival specialist: intercepts incoming stone rounds in mid-air
// when safe windows allow, immediately evades high-energy plumbum or close threats at full thrust,
// repairs early, and maneuvers rapidly while counter-attacking.
type Interceptor struct {
	sdk.BaseBot
}

func NewInterceptor(name string) *Interceptor {
	return &Interceptor{BaseBot: sdk.NewBaseBot(name)}
}

func (ic *Interceptor) Start(commandChan chan ui.Command) {
	ic.Bind(commandChan)
	step := 0
	evadeHold := 0
	var evadeGoal ui.Vector
	var unstuck sdk.WallUnstuck

	for !ic.IsStopped() {
		step++
		energy, life := ic.GetState()
		if ic.IsStopped() || life <= 0 {
			return
		}

		pos := ic.GetPosition()
		dir := ic.GetDirection()
		pills, enemies, packs, bunkerTargets := ic.ScanFull(0, 360, 280)
		if ic.IsStopped() {
			return
		}

		// 1. Active defense: intercept distant stone rounds, or evade at full thrust when urgent/heavy
		threat, impact, tImpact := sdk.FindIncomingThreat(pos, pills, 13.5, 4.0)
		if threat != nil {
			intercepted := false
			// Only spend a shot to intercept when there's enough lead time (>1.1s) and stone is available
			if threat.Material == ui.Stone && tImpact > 1.1 && energy >= 40 {
				if sdk.EnsureLoaded(&ic.BaseBot, ui.Stone) {
					tMeet := tImpact * 0.45
					if tMeet > 1.2 {
						tMeet = 1.2
					}
					meetPos := ui.Vector{
						X: threat.Pos.X + threat.Speed.X*tMeet,
						Y: threat.Pos.Y + threat.Speed.Y*tMeet,
						Z: threat.Pos.Z + threat.Speed.Z*tMeet - 0.5*9.8*tMeet*tMeet,
					}
					if meetPos.Z < pos.Z+1.5 {
						meetPos.Z = pos.Z + 1.5
					}
					bearing, elev, speed, _, ok := sdk.SolveBallistic3D(pos, meetPos, 40.0)
					if ok && ic.Aim(bearing, elev) {
						ic.Fire(speed)
						intercepted = true
					}
				}
			}
			// Always combine defense with fast evasion (especially against plumbum or close impacts)
			_ = intercepted
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 2
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 195)
			ic.Run(lf, rf)
			continue
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 195)
			ic.Run(lf, rf)
			continue
		}
		if lf, rf, stuck := unstuck.Check(pos, dir, 185); stuck {
			ic.Run(lf, rf)
			continue
		}

		// 2. Proactive repair and energy security
		if life < 105 && energy >= 60 {
			ic.Repair(16)
			energy, life = ic.GetState()
			if ic.IsStopped() || life <= 0 {
				return
			}
		}

		if energy <= 50 && sdk.SeekEnergyPack(&ic.BaseBot, pos, dir, packs, 185) {
			continue
		}

		// 3. Disengage if caught in crossfire or too close while hurt
		closest, closestDist := sdk.ClosestEnemy(pos, enemies)
		if closest != nil && (life < 75 || sdk.IsUnderCrossfire(pos, enemies, 70.0) || closestDist < 42.0) {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 185)
			ic.Run(lf, rf)
			continue
		}

		// 4. Load plumbum for counter-attack, forage if empty
		loaded := sdk.EnsureLoaded(&ic.BaseBot, ui.Plumbum)
		if !loaded {
			if ic.PickUp(ui.Plumbum, 2) == 0 {
				ic.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&ic.BaseBot, pos, dir, pills, 175) {
			continue
		}

		target, dist := sdk.PickOpportunisticTarget(pos, enemies, 48.0, 110.0)
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if bunkerTarget != nil && (target == nil || (dist > 55.0 && bunkerDist+12.0 < dist)) {
			if sdk.EngageBunkerTarget(&ic.BaseBot, pos, dir, energy, bunkerTargets, 175) {
				continue
			}
		}
		if target != nil {
			// Agile lateral strafing
			toTarget := sdk.Bearing(pos, target.Pos)
			strafeSign := 1.0
			if (step/4)%2 == 0 {
				strafeSign = -1.0
			}
			strafeAng := sdk.NormalizeAngle(toTarget + 85.0*strafeSign)
			rad := strafeAng * math.Pi / 180.0
			strafePt := ui.Vector{
				X: pos.X + 28.0*math.Cos(rad),
				Y: pos.Y + 28.0*math.Sin(rad),
			}
			if math.Abs(strafePt.X) > 135.0 || math.Abs(strafePt.Y) > 135.0 {
				strafePt = sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			}
			lf, rf := sdk.SteerTowards(pos, dir, strafePt, 165)
			ic.Run(lf, rf)

			if ic.IsLoaded() && energy >= 45 && dist <= 115.0 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 44.0)
				if ok && ic.Aim(bearing, elev) {
					ic.Fire(speed)
				}
			}
		} else {
			lf, rf := sdk.SteerTowards(pos, dir, sdk.PatrolPoint(pos, step), 155)
			ic.Run(lf, rf)
		}
	}
}
