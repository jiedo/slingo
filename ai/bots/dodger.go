package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Dodger actively detects incoming projectiles and evades perpendicular to their trajectory.
type Dodger struct {
	sdk.BaseBot
}

func NewDodger(name string) *Dodger {
	return &Dodger{BaseBot: sdk.NewBaseBot(name)}
}

func (d *Dodger) Start(commandChan chan ui.Command) {
	d.Bind(commandChan)
	step := 0

	for !d.IsStopped() {
		step++
		energy, life := d.GetState()
		if d.IsStopped() || life <= 0 {
			return
		}

		pos := d.GetPosition()
		dir := d.GetDirection()
		pills, enemies, packs := d.ScanAll(0, 360, 160)
		if d.IsStopped() {
			return
		}

		// Highest priority: evade incoming projectile predicted to land nearby
		threat, _, _ := sdk.FindIncomingThreat(pos, pills, 11.0, 3.8)
		if threat != nil {
			// Move perpendicular to incoming projectile velocity vector
			incAngle := math.Atan2(threat.Speed.Y, threat.Speed.X)
			side := math.Pi / 2.0
			if step%2 == 0 {
				side = -side
			}
			evadeAngle := incAngle + side
			evadePt := ui.Vector{
				X: pos.X + 24.0*math.Cos(evadeAngle),
				Y: pos.Y + 24.0*math.Sin(evadeAngle),
			}
			lf, rf := sdk.SteerTowards(pos, dir, evadePt, 110)
			d.Run(lf, rf)
			continue
		}

		if energy <= 42 && sdk.SeekEnergyPack(&d.BaseBot, pos, dir, packs, 85) {
			continue
		}

		if life < 65 && energy >= 60 {
			d.Repair(12)
		}

		loaded := sdk.EnsureLoaded(&d.BaseBot, ui.Plumbum)
		if !loaded {
			if d.PickUp(ui.Plumbum, 2) == 0 {
				d.PickUp(ui.Stone, 2)
			}
		}
		if !loaded && sdk.ForageGroundAmmo(&d.BaseBot, pos, dir, pills, 85) {
			continue
		}

		target, _ := sdk.ClosestEnemy(pos, enemies)
		if target != nil {
			// Continuous S-curve weaving to be hard to hit
			if (step/3)%2 == 0 {
				d.Run(55, 30)
			} else {
				d.Run(30, 55)
			}

			if d.IsLoaded() && energy >= 30 {
				vel := sdk.SlingVelocity(target)
				bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 44.0)
				if ok && d.Aim(bearing, elev) {
					d.Fire(speed)
				}
			}
		} else {
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{}, 45)
			d.Run(lf, rf)
		}
	}
}
