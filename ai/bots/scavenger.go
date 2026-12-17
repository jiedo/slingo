package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Scavenger actively navigates to collect intact ground ammo (including enemy rounds) for attrition fights.
type Scavenger struct {
	sdk.BaseBot
}

func NewScavenger(name string) *Scavenger {
	return &Scavenger{BaseBot: sdk.NewBaseBot(name)}
}

func findClosestGroundAmmo(pos ui.Vector, pills []*ui.Pill) (*ui.Pill, float64) {
	var best *ui.Pill
	bestScore := math.Inf(1)
	bestDist := 0.0

	for _, p := range pills {
		if p == nil || p.Is_carried {
			continue
		}
		// Only stationary ground balls
		sp := math.Sqrt(p.Speed.X*p.Speed.X + p.Speed.Y*p.Speed.Y + p.Speed.Z*p.Speed.Z)
		if sp > 0.5 {
			continue
		}
		d := sdk.Dist2D(pos, p.Pos)
		// Favor plumbum slightly over stone
		score := d
		if p.Material == ui.Plumbum {
			score *= 0.75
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

	for !sc.IsStopped() {
		energy, life := sc.GetState()
		if sc.IsStopped() || life <= 0 {
			return
		}

		if life < 70 && energy >= 60 {
			sc.Repair(15)
		}

		pos := sc.GetPosition()
		dir := sc.GetDirection()
		nPb, nSt := sc.GetCartridge()
		totalAmmo := nPb + nSt
		if sc.IsLoaded() {
			totalAmmo++
		}

		pills, enemies, packs := sc.ScanAll(0, 360, 170)
		if sc.IsStopped() {
			return
		}

		// Scavenger actively grabs nearby energy packs when below 50 energy
		if energy <= 50 && sdk.SeekEnergyPack(&sc.BaseBot, pos, dir, packs, 80) {
			continue
		}

		// When ammo is low, actively forage for intact ground rounds
		if totalAmmo <= 3 {
			ammo, ammoDist := findClosestGroundAmmo(pos, pills)
			if ammo != nil {
				if ammoDist <= 4.8 {
					sc.PickUp(ammo.Material, 3)
				} else {
					lf, rf := sdk.SteerTowards(pos, dir, ammo.Pos, 80)
					sc.Run(lf, rf)
				}
			}
		}

		sdk.EnsureLoaded(&sc.BaseBot, ui.Plumbum)

		target, dist := sdk.ClosestEnemy(pos, enemies)
		if target != nil {
			if totalAmmo > 3 {
				// Steady mid-range positioning when well supplied
				if dist < 35.0 {
					sc.Run(-30, -20)
				} else {
					sc.Run(22, 26)
				}
			}
			if sc.IsLoaded() && energy >= 28 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 45.0)
				if ok && sc.Aim(bearing, elev) {
					sc.Fire(speed)
				}
			}
		} else if totalAmmo > 3 {
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{}, 45)
			sc.Run(lf, rf)
		}
	}
}
