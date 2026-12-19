package core

import (
	"math"

	"slingo/glog"
	"slingo/ui"
)

func normalizeAngle(deg float64) float64 {
	deg = math.Mod(deg, 360.0)
	if deg < 0 {
		deg += 360.0
	}
	if deg >= 360.0 {
		deg = 0
	}
	return deg
}

func dist3D(a, b ui.Vector) float64 {
	dx := a.X - b.X
	dy := a.Y - b.Y
	dz := a.Z - b.Z
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func (self *Ground) updateWind() {
	if !self.windEnabled {
		self.wind = ui.Vector{}
		return
	}
	// Smooth random walk for wind direction and speed
	self.windAngle = normalizeAngle(self.windAngle + (self.rng.Float64()*2.0-1.0)*4.0)
	self.windSpeed = clampFloat(self.windSpeed+(self.rng.Float64()*2.0-1.0)*WindChangeRate, 0.5, MaxWindSpeed)
	rad := self.windAngle * math.Pi / 180.0
	self.wind = ui.Vector{
		X: self.windSpeed * math.Cos(rad),
		Y: self.windSpeed * math.Sin(rad),
		Z: 0,
	}
}

func (self *Ground) Update_ground() {
	dt := TickDT

	// 0. Evolve dynamic wind field
	self.updateWind()

	// 1. Update catapult kinematics & dynamics
	for _, cata := range self.catapults {
		self.updateCatapultPhysics(cata, dt)
	}

	// 2. Integrate in-flight ball trajectories
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}
		if ball.graceTicks > 0 {
			ball.graceTicks--
		}

		// Gravity + aerodynamic drag relative to wind
		relVx := ball.speed.X - self.wind.X
		relVy := ball.speed.Y - self.wind.Y
		relVz := ball.speed.Z - self.wind.Z

		ball.speed.X += (-self.air_drag * relVx) * dt
		ball.speed.Y += (-self.air_drag * relVy) * dt
		ball.speed.Z += (-self.air_drag*relVz - self.gravity) * dt

		ball.pos.X += ball.speed.X * dt
		ball.pos.Y += ball.speed.Y * dt
		ball.pos.Z += ball.speed.Z * dt

		// Out-of-bounds safeguard
		limit := self.halfSize * 2.0
		if math.Abs(ball.pos.X) > limit || math.Abs(ball.pos.Y) > limit {
			ball.destroyed = true
			ball.in_flight = false
		}
	}

	// 3. Mid-air ball-vs-ball interception
	self.resolveMidAirCollisions()

	// 4. Ball-vs-catapult hits
	self.resolveCatapultHits()

	// 5. Ball-vs-ground & scattered ammo impacts
	self.resolveGroundImpacts()

	// 6. Catapult touch-collects map energy packs
	self.resolveEnergyPackPickups()

	// 7. Apply terrain pool hazards (lava damage)
	self.resolveTerrainHazards()
}

func (self *Ground) updateCatapultPhysics(cata *Catapult, dt float64) {
	cata.mu.Lock()
	defer cata.mu.Unlock()

	if !cata.alive {
		return
	}

	fl := cata.left_wheel_force
	fr := cata.right_wheel_force

	// Continuous wheel propulsion consumes energy smoothly via fractional accumulator
	totalForce := math.Abs(fl) + math.Abs(fr)
	if totalForce > 0 {
		if cata.energy <= 0 {
			fl = 0
			fr = 0
		} else {
			cata.moveEnergyCarry += totalForce * WheelForceEnergyScale
			cost := int(cata.moveEnergyCarry)
			if cost > 0 {
				cata.moveEnergyCarry -= float64(cost)
				if cata.energy >= cost {
					cata.energy -= cost
				} else {
					scale := float64(cata.energy) / float64(cost)
					fl *= scale
					fr *= scale
					cata.energy = 0
				}
			}
		}
	}

	mass := float64(cata.TotalWeight())
	if mass <= 0 {
		mass = float64(DefaultWeight)
	}

	v := (cata.left_speed_scalar + cata.right_speed_scalar) / 2.0
	omega := (cata.right_speed_scalar - cata.left_speed_scalar) / WheelBase

	dirRadBefore := cata.direction * math.Pi / 180.0
	dhdx, dhdy := self.SlopeAt(cata.pos.X, cata.pos.Y)
	slopeAlong := dhdx*math.Cos(dirRadBefore) + dhdy*math.Sin(dirRadBefore)
	aSlope := -self.gravity * SlopeGravityScale * slopeAlong / math.Sqrt(1.0+slopeAlong*slopeAlong)

	aLinear := (fl+fr)*WheelThrustScale/mass + aSlope
	aAngular := (fr - fl) * WheelTurnScale / (mass * WheelBase)

	v += aLinear * dt
	omega += aAngular * dt

	// Apply spatially varying ground friction damping:
	// - Linear motion adds drivetrain braking when coasting or actively braking against velocity
	// - Angular motion experiences stronger skid-steer lateral scrubbing friction
	localFriction := self.FrictionAt(cata.pos.X, cata.pos.Y)
	linFriction := localFriction
	if (fl == 0 && fr == 0) || (fl+fr)*v < -1e-3 {
		linFriction += DrivetrainBrakeFriction
	}
	angFriction := localFriction * AngularFrictionScale

	v *= math.Exp(-linFriction * dt)
	omega *= math.Exp(-angFriction * dt)

	if math.Abs(v) < 1e-3 && math.Abs(slopeAlong) < 1e-2 {
		v = 0
	}
	if math.Abs(omega) < 1e-3 {
		omega = 0
	}

	// Update vehicle heading (turret aim_direction tracks chassis heading when turretLocked is enabled)
	cata.direction = normalizeAngle(cata.direction + omega*dt*180.0/math.Pi)
	if cata.turretLocked {
		if cata.aimOverrideTicks > 0 {
			cata.aimOverrideTicks--
		} else {
			cata.aim_direction = cata.direction
		}
	}
	dirRad := cata.direction * math.Pi / 180.0
	cosd := math.Cos(dirRad)
	sind := math.Sin(dirRad)

	prevZ := cata.pos.Z
	cata.pos.X += v * cosd * dt
	cata.pos.Y += v * sind * dt

	// Clamp to arena boundaries
	hitWall := false
	if cata.pos.X > self.halfSize {
		cata.pos.X = self.halfSize
		hitWall = true
	} else if cata.pos.X < -self.halfSize {
		cata.pos.X = -self.halfSize
		hitWall = true
	}
	if cata.pos.Y > self.halfSize {
		cata.pos.Y = self.halfSize
		hitWall = true
	} else if cata.pos.Y < -self.halfSize {
		cata.pos.Y = -self.halfSize
		hitWall = true
	}
	if hitWall {
		v = 0
		omega = 0
	}

	cata.pos.Z = self.HeightAt(cata.pos.X, cata.pos.Y)
	vz := (cata.pos.Z - prevZ) / dt

	cata.left_speed_scalar = v - omega*WheelBase/2.0
	cata.right_speed_scalar = v + omega*WheelBase/2.0

	cata.left_wheel_speed = ui.Vector{
		X: cata.left_speed_scalar * cosd,
		Y: cata.left_speed_scalar * sind,
		Z: vz,
	}
	cata.right_wheel_speed = ui.Vector{
		X: cata.right_speed_scalar * cosd,
		Y: cata.right_speed_scalar * sind,
		Z: vz,
	}

	// Sync carried balls' positions with catapult
	for _, b := range cata.balls {
		if b != nil && !b.destroyed {
			b.pos = cata.pos
		}
	}
	if cata.load_slot != nil && !cata.load_slot.destroyed {
		cata.load_slot.pos = cata.pos
	}
}

func (self *Ground) resolveMidAirCollisions() {
	n := len(self.balls)
	for i := 0; i < n; i++ {
		a := self.balls[i]
		if a == nil || a.destroyed || !a.in_flight {
			continue
		}
		for j := i + 1; j < n; j++ {
			b := self.balls[j]
			if b == nil || b.destroyed || !b.in_flight {
				continue
			}
			if dist3D(a.pos, b.pos) > a.radius+b.radius {
				continue
			}

			switch {
			case a.material == ui.Stone && b.material == ui.Stone:
				// 石弹拦截石弹后两个石弹都粉碎
				a.destroyed = true
				a.in_flight = false
				b.destroyed = true
				b.in_flight = false
				glog.Infof("[tick %d] mid-air collision: stone vs stone -> both shattered", self.tick)
				self.recordEvent(FrameEvent{
					Type:   "shatter",
					Pos:    toVec3(a.pos),
					Detail: "stone vs stone",
				})

			case a.material == ui.Plumbum && b.material == ui.Plumbum:
				// 两铅弹拦截后弹性碰撞变换轨道，落下砸中战车依然具有破坏性
				elasticCollision3D(a, b)
				glog.Infof("[tick %d] mid-air collision: plumbum vs plumbum -> elastic bounce", self.tick)
				self.recordEvent(FrameEvent{
					Type:   "bounce",
					Pos:    toVec3(a.pos),
					Detail: "plumbum vs plumbum",
				})

			default:
				// 铅弹可击碎石弹，击碎后的碎片无伤害，铅弹动能减弱，轨道改变
				pb, st := a, b
				if a.material == ui.Stone {
					pb, st = b, a
				}
				st.destroyed = true
				st.in_flight = false

				mPb := float64(pb.weight)
				mSt := float64(st.weight)
				denom := mPb + mSt
				pb.speed.X = (mPb*pb.speed.X + 0.5*mSt*st.speed.X) / denom
				pb.speed.Y = (mPb*pb.speed.Y + 0.5*mSt*st.speed.Y) / denom
				pb.speed.Z = (mPb*pb.speed.Z + 0.5*mSt*st.speed.Z) / denom
				glog.Infof("[tick %d] mid-air collision: plumbum shattered stone", self.tick)
				self.recordEvent(FrameEvent{
					Type:   "shatter",
					Pos:    toVec3(st.pos),
					Detail: "plumbum shattered stone",
				})
			}
		}
	}
}

func elasticCollision3D(a, b *Ball) {
	nx := b.pos.X - a.pos.X
	ny := b.pos.Y - a.pos.Y
	nz := b.pos.Z - a.pos.Z
	dist := math.Sqrt(nx*nx + ny*ny + nz*nz)
	if dist < 1e-6 {
		nx, ny, nz = 1, 0, 0
	} else {
		nx /= dist
		ny /= dist
		nz /= dist
	}

	rvx := a.speed.X - b.speed.X
	rvy := a.speed.Y - b.speed.Y
	rvz := a.speed.Z - b.speed.Z
	velAlongNormal := rvx*nx + rvy*ny + rvz*nz
	if velAlongNormal <= 0 {
		return
	}

	mA := float64(a.weight)
	mB := float64(b.weight)
	impulse := 2.0 * velAlongNormal / (1.0/mA + 1.0/mB)

	a.speed.X -= (impulse / mA) * nx
	a.speed.Y -= (impulse / mA) * ny
	a.speed.Z -= (impulse / mA) * nz

	b.speed.X += (impulse / mB) * nx
	b.speed.Y += (impulse / mB) * ny
	b.speed.Z += (impulse / mB) * nz
}

func (self *Ground) resolveCatapultHits() {
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}
		for _, cata := range self.catapults {
			if cata == nil || !cata.IsAlive() {
				continue
			}
			if ball.owner == cata && ball.graceTicks > 0 {
				continue
			}

			cata.mu.RLock()
			targetCenter := ui.Vector{X: cata.pos.X, Y: cata.pos.Y, Z: cata.pos.Z + MuzzleHeight*0.5}
			hitDist := cata.radius + ball.radius
			cata.mu.RUnlock()

			if dist3D(ball.pos, targetCenter) <= hitDist {
				speedSq := ball.speed.X*ball.speed.X + ball.speed.Y*ball.speed.Y + ball.speed.Z*ball.speed.Z
				damage := int(math.Round(0.5 * float64(ball.weight) * speedSq * DamageScale))
				if damage < 1 {
					damage = 1
				}

				cata.mu.Lock()
				cata.life -= damage
				remainingLife := cata.life
				cataName := cata.name
				cata.mu.Unlock()

				// 砸中战车的石弹和铅弹完好
				ball.in_flight = false
				ball.speed = ui.Vector{}
				ball.pos.Z = self.HeightAt(ball.pos.X, ball.pos.Y)
				ball.owner = nil

				glog.Infof("[tick %d] HIT! %s took %d kinetic damage (life=%d)", self.tick, cataName, damage, remainingLife)
				self.recordEvent(FrameEvent{
					Type:   "hit",
					Target: cataName,
					Pos:    toVec3(ball.pos),
					Damage: damage,
					Detail: materialName(ball.material),
				})
				if remainingLife <= 0 {
					glog.Infof("[tick %d] %s destroyed!", self.tick, cataName)
					self.recordEvent(FrameEvent{
						Type:   "destroy",
						Target: cataName,
						Pos:    toVec3(ball.pos),
					})
					cata.kill()
				}
				break
			}
		}
	}
}

func (self *Ground) resolveGroundImpacts() {
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}
		terrainZ := self.HeightAt(ball.pos.X, ball.pos.Y)
		if ball.pos.Z > terrainZ {
			continue
		}

		ball.pos.Z = terrainZ
		ball.in_flight = false
		ball.speed = ui.Vector{}
		ball.owner = nil

		// Check if it landed on any scattered ammo on the ground
		hitScattered := false
		for _, other := range self.balls {
			if other == nil || other == ball || other.destroyed || other.is_carried || other.in_flight {
				continue
			}
			if math.Hypot(ball.pos.X-other.pos.X, ball.pos.Y-other.pos.Y) <= ball.radius+other.radius {
				hitScattered = true
				// 砸中散落的弹药时，石弹都破碎，铅弹完好
				if other.material == ui.Stone {
					other.destroyed = true
				}
			}
		}
		if hitScattered && ball.material == ui.Stone {
			ball.destroyed = true
		}
	}
}

func (self *Ground) resolveEnergyPackPickups() {
	for _, pack := range self.energyPacks {
		if pack == nil || pack.consumed {
			continue
		}
		for _, cata := range self.catapults {
			if cata == nil || !cata.IsAlive() {
				continue
			}
			cata.mu.Lock()
			if !cata.alive {
				cata.mu.Unlock()
				continue
			}
			dist := math.Hypot(cata.pos.X-pack.pos.X, cata.pos.Y-pack.pos.Y)
			if dist > cata.radius+pack.radius {
				cata.mu.Unlock()
				continue
			}
			// Absorb pack if energy is below capacity (or always absorb on contact)
			before := cata.energy
			cata.energy += pack.amount
			if cata.energy > cata.capacity_energy {
				cata.energy = cata.capacity_energy
			}
			gained := cata.energy - before
			cataName := cata.name
			cata.mu.Unlock()

			pack.consumed = true
			glog.Infof("[tick %d] %s collected energy pack (+%d, energy=%d)", self.tick, cataName, gained, before+gained)
			self.recordEvent(FrameEvent{
				Type:   "pickup_energy",
				Actor:  cataName,
				Pos:    toVec3(pack.pos),
				Damage: gained,
			})
			break
		}
	}
}

func (self *Ground) resolveTerrainHazards() {
	if self.terrain == nil {
		return
	}
	for _, cata := range self.catapults {
		if cata == nil || !cata.IsAlive() {
			continue
		}
		cata.mu.Lock()
		if !cata.alive {
			cata.mu.Unlock()
			continue
		}
		pos := cata.pos
		ob := self.terrain.ObstacleAt(pos.X, pos.Y)
		if ob == nil || ob.Kind != ObstacleLava {
			cata.mu.Unlock()
			continue
		}
		dmg := LavaDamagePerTick
		if dmg < 1 {
			dmg = 1
		}
		cata.life -= dmg
		remainingLife := cata.life
		cataName := cata.name
		cata.mu.Unlock()

		glog.Infof("[tick %d] LAVA! %s took %d burn damage (life=%d)", self.tick, cataName, dmg, remainingLife)
		self.recordEvent(FrameEvent{
			Type:   "lava_damage",
			Target: cataName,
			Pos:    toVec3(pos),
			Damage: dmg,
			Detail: "lava",
		})
		if remainingLife <= 0 {
			glog.Infof("[tick %d] %s destroyed by lava!", self.tick, cataName)
			self.recordEvent(FrameEvent{
				Type:   "destroy",
				Target: cataName,
				Pos:    toVec3(pos),
				Detail: "lava",
			})
			cata.kill()
		}
	}
}

func (self *Ground) Refresh_ground() {
	// Compact destroyed balls
	active := self.balls[:0]
	for _, ball := range self.balls {
		if ball != nil && !ball.destroyed {
			active = append(active, ball)
		}
	}
	self.balls = active

	// Compact consumed energy packs and periodically respawn new ones
	activePacks := self.energyPacks[:0]
	for _, pack := range self.energyPacks {
		if pack != nil && !pack.consumed {
			activePacks = append(activePacks, pack)
		}
	}
	self.energyPacks = activePacks
	if self.energyPacksEnabled && self.energyPackRespawnTicks > 0 &&
		self.tick > 0 && self.tick%self.energyPackRespawnTicks == 0 &&
		len(self.energyPacks) < self.energyPackMax {
		self.spawnRandomEnergyPack()
	}

	// Regenerate energy for alive catapults (0 disables energy regeneration)
	if self.energyRegen > 0 {
		for _, cata := range self.catapults {
			cata.mu.Lock()
			if cata.alive {
				if cata.energy < cata.capacity_energy {
					cata.energyRegenCarry += self.energyRegen
					gain := int(cata.energyRegenCarry)
					if gain > 0 {
						cata.energyRegenCarry -= float64(gain)
						cata.energy += gain
						if cata.energy >= cata.capacity_energy {
							cata.energy = cata.capacity_energy
							cata.energyRegenCarry = 0
						}
					}
				} else {
					cata.energyRegenCarry = 0
				}
			}
			cata.mu.Unlock()
		}
	}

	self.clearEvents()
	self.tick++
}
