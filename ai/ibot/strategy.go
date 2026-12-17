package ibot

import (
	"math"

	"slingo/ui"
)

func (self *Slingo) Init() {
	if self.name == "" {
		self.name = "ibot"
	}
	if self.stop_chan == nil {
		self.stop_chan = make(chan struct{})
	}
}

func (self *Slingo) Start(command_chan chan ui.Command) {
	self.command_chan = command_chan
	step := 0

	for !self.isStopped() {
		step++
		energy, life := self.get_state()
		if self.isStopped() || life <= 0 {
			return
		}

		// Repair when damaged and energy is ample
		if life < 50 && energy >= 60 {
			self.repair(10)
		}

		// Ensure a round is loaded
		if !self.is_loaded() {
			nPlumbum, nStone := self.get_cartridge()
			if nPlumbum > 0 {
				self.reload(ui.Plumbum)
			} else if nStone > 0 {
				self.reload(ui.Stone)
			} else {
				// Try picking up nearby ammo on the ground
				if self.pick_up(ui.Plumbum, 2) == 0 {
					self.pick_up(ui.Stone, 2)
				}
			}
		}

		pos := self.get_position()
		_, enemies := self.scan(0, 360, 150)
		if self.isStopped() {
			return
		}

		if len(enemies) > 0 {
			// Pick closest enemy
			target := enemies[0]
			bestDist := math.Hypot(target.Pos.X-pos.X, target.Pos.Y-pos.Y)
			for _, e := range enemies[1:] {
				d := math.Hypot(e.Pos.X-pos.X, e.Pos.Y-pos.Y)
				if d < bestDist {
					bestDist = d
					target = e
				}
			}

			dx := target.Pos.X - pos.X
			dy := target.Pos.Y - pos.Y
			bearing := math.Atan2(dy, dx) * 180.0 / math.Pi
			if bearing < 0 {
				bearing += 360.0
			}
			if bearing >= 360.0 {
				bearing = 0
			}

			// Estimate firing speed at 45 deg elevation: R = v^2 / g
			elev := 45.0
			speed := math.Sqrt(bestDist * 9.8)
			if speed < 5.0 {
				speed = 5.0
			}

			if self.is_loaded() && energy >= 25 {
				if self.aim(bearing, elev) {
					self.fire(speed)
				}
			}

			// Light evasive maneuvering between shots
			if step%2 == 0 {
				self.run(20, 12)
			} else {
				self.run(12, 20)
			}
		} else {
			// Patrol slowly if no enemy in scan range
			self.run(15, 10)
		}
	}
}
