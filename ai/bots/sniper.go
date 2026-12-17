package bots

import (
	"math"

	"slingo/ai/sdk"
	"slingo/ui"
)

// Sniper prioritizes plumbum rounds, 3D lead ballistics, and mid-to-long range kiting.
type Sniper struct {
	sdk.BaseBot
}

func NewSniper(name string) *Sniper {
	return &Sniper{BaseBot: sdk.NewBaseBot(name)}
}

func (s *Sniper) Start(commandChan chan ui.Command) {
	s.Bind(commandChan)

	for !s.IsStopped() {
		energy, life := s.GetState()
		if s.IsStopped() || life <= 0 {
			return
		}

		// Repair early when moderately damaged and energy allows
		if life < 65 && energy >= 60 {
			s.Repair(15)
		}

		loaded := sdk.EnsureLoaded(&s.BaseBot, ui.Plumbum)
		if !loaded {
			if s.PickUp(ui.Plumbum, 2) == 0 {
				s.PickUp(ui.Stone, 2)
			}
		}

		pos := s.GetPosition()
		dir := s.GetDirection()
		pills, enemies, packs := s.ScanAll(0, 360, 180)
		if s.IsStopped() {
			return
		}

		// When energy is low, prioritize collecting map energy packs
		if energy <= 42 && sdk.SeekEnergyPack(&s.BaseBot, pos, dir, packs, 80) {
			continue
		}

		if !loaded && sdk.ForageGroundAmmo(&s.BaseBot, pos, dir, pills, 75) {
			continue
		}

		target, dist := sdk.ClosestEnemy(pos, enemies)
		if target == nil {
			// Slow patrol toward arena center
			lf, rf := sdk.SteerTowards(pos, dir, ui.Vector{X: 0, Y: 0, Z: 0}, 35)
			s.Run(lf, rf)
			continue
		}

		// Maintain optimal sniper distance [42m, 78m]
		if dist < 42.0 {
			// Kite away from enemy
			awayDir := sdk.NormalizeAngle(sdk.Bearing(target.Pos, pos))
			rad := awayDir * math.Pi / 180.0
			kiteGoal := ui.Vector{X: pos.X + 25*math.Cos(rad), Y: pos.Y + 25*math.Sin(rad)}
			lf, rf := sdk.SteerTowards(pos, dir, kiteGoal, 65)
			s.Run(lf, rf)
		} else if dist > 78.0 {
			lf, rf := sdk.SteerTowards(pos, dir, target.Pos, 55)
			s.Run(lf, rf)
		} else {
			// Gentle lateral drift to throw off enemy static shots
			s.Run(12, 16)
		}

		if s.IsLoaded() && energy >= 30 {
			vel := sdk.SlingVelocity(target)
			bearing, elev, speed, _, ok := sdk.SolveLeadShot(pos, target.Pos, vel, 42.0)
			if ok && s.Aim(bearing, elev) {
				s.Fire(speed)
			}
		}
	}
}
