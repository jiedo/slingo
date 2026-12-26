package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Survivor prioritizes staying alive above quick kills: avoids crossfire, maintains high HP and
// energy reserves, dodges aggressively at full thrust, and only takes low-risk opportunistic shots
// or closes out 1v1 endgames.
type Survivor struct {
	sdk.BaseBot
}

func NewSurvivor(name string) *Survivor {
	return &Survivor{BaseBot: sdk.NewBaseBot(name)}
}

func (sv *Survivor) Start(commandChan chan ui.Command) {
	sv.Bind(commandChan)
	step := 0
	evadeHold := 0
	var evadeGoal ui.Vector
	var unstuck sdk.WallUnstuck

	for !sv.IsStopped() {
		step++
		energy, life := sv.GetState()
		if sv.IsStopped() || life <= 0 {
			return
		}

		pos := sv.GetPosition()
		dir := sv.GetDirection()
		pills, enemies, packs, bunkerTargets := sv.ScanFull(0, 360, 290)
		if sv.IsStopped() {
			return
		}

		// 1. Absolute top priority: full-thrust evasion against incoming shells
		threat, impact, _ := sdk.FindIncomingThreat(pos, pills, 15.0, 4.2)
		if threat != nil {
			evadeGoal = sdk.ComputeEvadePoint(pos, dir, threat, impact, enemies)
			evadeHold = 2
		}
		if evadeHold > 0 {
			evadeHold--
			lf, rf := sdk.SteerTowards(pos, dir, evadeGoal, 200)
			sv.Run(lf, rf)
			continue
		}
		if lf, rf, stuck := unstuck.Check(pos, dir, 190); stuck {
			sv.Run(lf, rf)
			continue
		}

		// 2. Repair proactively whenever damaged and energy reserve allows
		if life < 125 && energy >= 60 {
			sv.Repair(18)
			energy, life = sv.GetState()
			if sv.IsStopped() || life <= 0 {
				return
			}
		}

		// 3. Keep deep energy reserves for emergency evasion & repair
		if energy <= 62 && sdk.SeekEnergyPack(&sv.BaseBot, pos, dir, packs, 190) {
			continue
		}

		// 4. Escape crossfire or overly close enemies immediately
		closest, closestDist := sdk.ClosestEnemy(pos, enemies)
		if closest != nil && (life < 95 || sdk.IsUnderCrossfire(pos, enemies, 82.0) || closestDist < 62.0) {
			retreatPt := sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			lf, rf := sdk.SteerTowards(pos, dir, retreatPt, 195)
			sv.Run(lf, rf)
			// Only take a parting shot if already loaded, high energy, and target is very low HP
			if sv.IsLoaded() && energy >= 80 && closest.Life <= 45 {
				vel := sdk.SlingVelocity(closest)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, closest.Pos, vel, 42.0)
				if ok && sv.Aim(bearing, elev) {
					sv.Fire(speed)
				}
			}
			continue
		}

		// 5. Quietly keep ammo topped up when safe
		loaded := sdk.EnsureLoaded(&sv.BaseBot, ui.Plumbum)
		if !loaded {
			if sv.PickUp(ui.Plumbum, 2) == 0 {
				sv.PickUp(ui.Stone, 2)
			}
			if sdk.ForageGroundAmmo(&sv.BaseBot, pos, dir, pills, 175) {
				continue
			}
		}

		// 6. Positioning & disciplined opportunistic firing
		bunkerTarget, bunkerDist := sdk.PickBunkerTarget(pos, bunkerTargets)
		if len(enemies) == 0 {
			if bunkerTarget != nil && sdk.EngageBunkerTarget(&sv.BaseBot, pos, dir, energy, bunkerTargets, 175) {
				continue
			}
			// Cruise along a safe outer-ring patrol path rather than sitting still
			lf, rf := sdk.SteerTowards(pos, dir, sdk.PatrolPoint(pos, step), 155)
			sv.Run(lf, rf)
			continue
		}
		if bunkerTarget != nil && closestDist > 65.0 && bunkerDist+12.0 < closestDist {
			if sdk.EngageBunkerTarget(&sv.BaseBot, pos, dir, energy, bunkerTargets, 175) {
				continue
			}
		}

		// Pick weakened or safe-distance target
		target, dist := sdk.PickOpportunisticTarget(pos, enemies, 65.0, 125.0)
		if target == nil {
			continue
		}

		// Always stay mobile: fast lateral orbit at safe standoff distance
		toTarget := sdk.Bearing(pos, target.Pos)
		orbitSign := 1.0
		if (step/5)%2 == 0 {
			orbitSign = -1.0
		}
		if dist > 125.0 && len(enemies) == 1 {
			// In 1v1 endgame, close slightly to reliable range
			lf, rf := sdk.SteerTowards(pos, dir, target.Pos, 170)
			sv.Run(lf, rf)
		} else {
			tangent := sdk.NormalizeAngle(toTarget + 92.0*orbitSign)
			rad := tangent * math.Pi / 180.0
			orbitPt := ui.Vector{
				X: pos.X + 32.0*math.Cos(rad),
				Y: pos.Y + 32.0*math.Sin(rad),
			}
			// Keep away from walls
			if math.Abs(orbitPt.X) > 135.0 || math.Abs(orbitPt.Y) > 135.0 {
				orbitPt = sdk.ComputeSafeRetreatPoint(pos, enemies, packs)
			}
			lf, rf := sdk.SteerTowards(pos, dir, orbitPt, 165)
			sv.Run(lf, rf)
		}

		// In multi-bot melee, conserve energy and only fire when well-supplied or finishing a weak target.
		// In 1v1 endgame, fire steadily while keeping an evasion reserve.
		canFire := false
		if len(enemies) == 1 {
			canFire = energy >= 52
		} else if target.Life <= 65 && energy >= 60 {
			canFire = true
		} else if energy >= 86 && dist <= 115.0 {
			canFire = true
		}

		if canFire && sv.IsLoaded() {
			vel := sdk.SlingVelocity(target)
			bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 42.0)
			if ok && sv.Aim(bearing, elev) {
				sv.Fire(speed)
			}
		}
	}
}
