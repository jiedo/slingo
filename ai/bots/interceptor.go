package bots

import (
	"slingo/ai/sdk"
	"slingo/ui"
)

// Interceptor monitors incoming projectiles and attempts mid-air interception with stone rounds,
// counter-attacking enemies during safe windows.
type Interceptor struct {
	sdk.BaseBot
}

func NewInterceptor(name string) *Interceptor {
	return &Interceptor{BaseBot: sdk.NewBaseBot(name)}
}

func (ic *Interceptor) Start(commandChan chan ui.Command) {
	ic.Bind(commandChan)
	step := 0

	for !ic.IsStopped() {
		step++
		energy, life := ic.GetState()
		if ic.IsStopped() || life <= 0 {
			return
		}

		if life < 55 && energy >= 60 {
			ic.Repair(12)
		}

		pos := ic.GetPosition()
		dir := ic.GetDirection()
		pills, enemies, packs := ic.ScanAll(0, 360, 250)
		if ic.IsStopped() {
			return
		}

		if energy <= 40 && sdk.SeekEnergyPack(&ic.BaseBot, pos, dir, packs, 80) {
			continue
		}

		// Check for incoming threat to intercept in mid-air
		threat, _, tImpact := sdk.FindIncomingThreat(pos, pills, 12.0, 3.5)
		if threat != nil && tImpact > 0.7 && energy >= 25 {
			// Prefer stone for economical mid-air interception
			if sdk.EnsureLoaded(&ic.BaseBot, ui.Stone) {
				// Aim at where the threat will be in ~0.5 * tImpact seconds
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
					continue
				}
			}
		}

		// No urgent threat: load plumbum if available and counter-attack
		loaded := sdk.EnsureLoaded(&ic.BaseBot, ui.Plumbum)
		if !loaded {
			if ic.PickUp(ui.Plumbum, 2) == 0 {
				ic.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&ic.BaseBot, pos, dir, pills, 75) {
			continue
		}

		target, _ := sdk.ClosestEnemy(pos, enemies)
		if target != nil {
			if ic.IsLoaded() && energy >= 30 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 45.0)
				if ok && ic.Aim(bearing, elev) {
					ic.Fire(speed)
				}
			}
			// Moderate repositioning
			if step%2 == 0 {
				ic.Run(28, 18)
			} else {
				ic.Run(18, 28)
			}
		} else {
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{}, 40)
			ic.Run(lf, rf)
		}
	}
}
