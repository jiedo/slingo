package core

import (
	"fmt"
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

	// 1.5. Resolve vehicle-to-vehicle 2D collisions (separation, impulse, ram damage)
	self.resolveCatapultCollisions()

	// 1.6. Resolve vehicle-to-bunker structural collisions
	self.resolveBunkerVehicleCollisions()

	// 2. Integrate in-flight ball trajectories
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}
		if ball.graceTicks > 0 {
			ball.graceTicks--
		}

		ball.prevPos = ball.pos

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
			ball.rolling = false
		}
	}

	// 2.5. Integrate rolling ground projectiles & run automated bunker defenses
	self.updateRollingBalls(dt)
	self.updateBunkers()

	// 3. Mid-air ball-vs-ball interception
	self.resolveMidAirCollisions()

	// 4. Ball-vs-catapult hits (shielded by terrain ridges and bunker walls)
	self.resolveCatapultHits()

	// 4.5. Ball-vs-bunker structural & turret hits
	self.resolveBunkerProjectileHits()

	// 5. Ball-vs-ground & scattered ammo impacts
	self.resolveGroundImpacts()

	// 6. Catapult touch-collects map energy packs & ammo packs
	self.resolveEnergyPackPickups()
	self.resolveAmmoPackPickups()

	// 7. Apply terrain pool hazards (lava damage)
	self.resolveTerrainHazards()

	// 8. Process automatic vehicle respawns when enabled
	self.processRespawns()
}

func (self *Ground) updateCatapultPhysics(cata *Catapult, dt float64) {
	cata.mu.Lock()
	defer cata.mu.Unlock()

	if !cata.alive {
		return
	}

	cata.prevPos = cata.pos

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

func (self *Ground) resolveCatapultCollisions() {
	n := len(self.catapults)
	if n < 2 {
		return
	}

	const separationPasses = 2
	for pass := 0; pass < separationPasses; pass++ {
		for i := 0; i < n; i++ {
			a := self.catapults[i]
			if a == nil || !a.IsAlive() {
				continue
			}
			for j := i + 1; j < n; j++ {
				b := self.catapults[j]
				if b == nil || !b.IsAlive() {
					continue
				}

				// Always lock in canonical index order (i < j) to avoid deadlock.
				a.mu.Lock()
				b.mu.Lock()
				if !a.alive || !b.alive {
					b.mu.Unlock()
					a.mu.Unlock()
					continue
				}

				dx := b.pos.X - a.pos.X
				dy := b.pos.Y - a.pos.Y
				minDist := a.radius + b.radius
				distSq := dx*dx + dy*dy
				if distSq >= minDist*minDist {
					b.mu.Unlock()
					a.mu.Unlock()
					continue
				}

				dist := math.Sqrt(distSq)
				var nx, ny float64
				if dist < 1e-6 {
					nx, ny = 1.0, 0.0
				} else {
					nx = dx / dist
					ny = dy / dist
				}
				overlap := minDist - dist

				mA := float64(a.TotalWeight())
				if mA <= 0 {
					mA = float64(DefaultWeight)
				}
				mB := float64(b.TotalWeight())
				if mB <= 0 {
					mB = float64(DefaultWeight)
				}
				invA := 1.0 / mA
				invB := 1.0 / mB
				invSum := invA + invB

				// Mass-weighted positional separation
				pushA := overlap * (invA / invSum)
				pushB := overlap * (invB / invSum)
				a.pos.X = clampFloat(a.pos.X-nx*pushA, -self.halfSize, self.halfSize)
				a.pos.Y = clampFloat(a.pos.Y-ny*pushA, -self.halfSize, self.halfSize)
				a.pos.Z = self.HeightAt(a.pos.X, a.pos.Y)

				b.pos.X = clampFloat(b.pos.X+nx*pushB, -self.halfSize, self.halfSize)
				b.pos.Y = clampFloat(b.pos.Y+ny*pushB, -self.halfSize, self.halfSize)
				b.pos.Z = self.HeightAt(b.pos.X, b.pos.Y)

				// Keep carried ammo synced after separation
				syncCarriedBallsLocked(a)
				syncCarriedBallsLocked(b)

				var ramDmgA, ramDmgB int
				var lifeA, lifeB int
				var nameA, nameB string
				var contactPos ui.Vector

				if pass == 0 {
					// Current linear & angular speeds from differential drive state
					vA := (a.left_speed_scalar + a.right_speed_scalar) / 2.0
					omegaA := (a.right_speed_scalar - a.left_speed_scalar) / WheelBase
					dirA := a.direction * math.Pi / 180.0
					cosA, sinA := math.Cos(dirA), math.Sin(dirA)

					vB := (b.left_speed_scalar + b.right_speed_scalar) / 2.0
					omegaB := (b.right_speed_scalar - b.left_speed_scalar) / WheelBase
					dirB := b.direction * math.Pi / 180.0
					cosB, sinB := math.Cos(dirB), math.Sin(dirB)

					// Relative velocity of B with respect to A along collision normal (A -> B)
					rvx := vB*cosB - vA*cosA
					rvy := vB*sinB - vA*sinA
					velAlongNormal := rvx*nx + rvy*ny

					if velAlongNormal < 0 {
						impulse := -(1.0 + VehicleCollisionRestitution) * velAlongNormal / invSum
						dvAx := -(impulse * invA) * nx
						dvAy := -(impulse * invA) * ny
						dvBx := (impulse * invB) * nx
						dvBy := (impulse * invB) * ny

						// Project impulse onto each vehicle's heading (linear) and perpendicular (glancing deflection)
						vA += dvAx*cosA + dvAy*sinA
						latA := -dvAx*sinA + dvAy*cosA
						omegaA += latA * VehicleCollisionSpinScale / WheelBase

						vB += dvBx*cosB + dvBy*sinB
						latB := -dvBx*sinB + dvBy*cosB
						omegaB += latB * VehicleCollisionSpinScale / WheelBase

						applyVehicleSpeedsLocked(a, vA, omegaA, cosA, sinA)
						applyVehicleSpeedsLocked(b, vB, omegaB, cosB, sinB)

						// Optional high-speed ramming damage (heavier vehicle deals more damage to lighter one)
						closingSpeed := -velAlongNormal
						if closingSpeed > RamDamageMinSpeed {
							excess := closingSpeed - RamDamageMinSpeed
							rawA := int(math.Round(excess * RamDamageScale * (mB / (mA + mB)) * 2.0))
							rawB := int(math.Round(excess * RamDamageScale * (mA / (mA + mB)) * 2.0))
							if rawA > RamDamageMax {
								rawA = RamDamageMax
							}
							if rawB > RamDamageMax {
								rawB = RamDamageMax
							}
							if rawA > 0 {
								a.life -= rawA
								ramDmgA = rawA
								lifeA = a.life
							}
							if rawB > 0 {
								b.life -= rawB
								ramDmgB = rawB
								lifeB = b.life
							}
							nameA = a.name
							nameB = b.name
							contactPos = ui.Vector{
								X: 0.5 * (a.pos.X + b.pos.X),
								Y: 0.5 * (a.pos.Y + b.pos.Y),
								Z: 0.5*(a.pos.Z+b.pos.Z) + MuzzleHeight*0.5,
							}
						}
					}
				}

				b.mu.Unlock()
				a.mu.Unlock()

				if ramDmgA > 0 {
					glog.Infof("[tick %d] RAM! %s took %d collision damage from %s (life=%d)", self.tick, nameA, ramDmgA, nameB, lifeA)
					self.recordEvent(FrameEvent{
						Type:   "hit",
						Actor:  nameB,
						Target: nameA,
						Pos:    toVec3(contactPos),
						Damage: ramDmgA,
						Detail: "ram",
					})
					if lifeA <= 0 {
						glog.Infof("[tick %d] %s destroyed by collision!", self.tick, nameA)
						self.recordEvent(FrameEvent{
							Type:   "destroy",
							Actor:  nameB,
							Target: nameA,
							Pos:    toVec3(contactPos),
							Detail: "ram",
						})
						a.kill()
					}
				}
				if ramDmgB > 0 {
					glog.Infof("[tick %d] RAM! %s took %d collision damage from %s (life=%d)", self.tick, nameB, ramDmgB, nameA, lifeB)
					self.recordEvent(FrameEvent{
						Type:   "hit",
						Actor:  nameA,
						Target: nameB,
						Pos:    toVec3(contactPos),
						Damage: ramDmgB,
						Detail: "ram",
					})
					if lifeB <= 0 {
						glog.Infof("[tick %d] %s destroyed by collision!", self.tick, nameB)
						self.recordEvent(FrameEvent{
							Type:   "destroy",
							Actor:  nameA,
							Target: nameB,
							Pos:    toVec3(contactPos),
							Detail: "ram",
						})
						b.kill()
					}
				}
			}
		}
	}
}

func syncCarriedBallsLocked(cata *Catapult) {
	for _, b := range cata.balls {
		if b != nil && !b.destroyed {
			b.pos = cata.pos
		}
	}
	if cata.load_slot != nil && !cata.load_slot.destroyed {
		cata.load_slot.pos = cata.pos
	}
}

func applyVehicleSpeedsLocked(cata *Catapult, v, omega, cosd, sind float64) {
	cata.left_speed_scalar = v - omega*WheelBase/2.0
	cata.right_speed_scalar = v + omega*WheelBase/2.0
	cata.left_wheel_speed.X = cata.left_speed_scalar * cosd
	cata.left_wheel_speed.Y = cata.left_speed_scalar * sind
	cata.right_wheel_speed.X = cata.right_speed_scalar * cosd
	cata.right_wheel_speed.Y = cata.right_speed_scalar * sind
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
			hit, toi := sweptSpheresTOI(a.prevPos, a.pos, a.radius, b.prevPos, b.pos, b.radius)
			if !hit {
				continue
			}

			// Move both balls to exact time-of-impact positions
			hitA := lerpVec3(a.prevPos, a.pos, toi)
			hitB := lerpVec3(b.prevPos, b.pos, toi)
			a.pos = hitA
			b.pos = hitB
			remDT := (1.0 - toi) * TickDT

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
				if remDT > 0 {
					a.prevPos = hitA
					b.prevPos = hitB
					a.pos.X += a.speed.X * remDT
					a.pos.Y += a.speed.Y * remDT
					a.pos.Z += a.speed.Z * remDT
					b.pos.X += b.speed.X * remDT
					b.pos.Y += b.speed.Y * remDT
					b.pos.Z += b.speed.Z * remDT
				}
				glog.Infof("[tick %d] mid-air collision: plumbum vs plumbum -> elastic bounce", self.tick)
				self.recordEvent(FrameEvent{
					Type:   "bounce",
					Pos:    toVec3(hitA),
					Detail: "plumbum vs plumbum",
				})

			default:
				// 铅弹可击碎石弹，击碎后的碎片无伤害，铅弹动能减弱，轨道改变
				pb, st := a, b
				pbHit := hitA
				if a.material == ui.Stone {
					pb, st = b, a
					pbHit = hitB
				}
				st.destroyed = true
				st.in_flight = false

				mPb := float64(pb.weight)
				mSt := float64(st.weight)
				denom := mPb + mSt
				pb.speed.X = (mPb*pb.speed.X + 0.5*mSt*st.speed.X) / denom
				pb.speed.Y = (mPb*pb.speed.Y + 0.5*mSt*st.speed.Y) / denom
				pb.speed.Z = (mPb*pb.speed.Z + 0.5*mSt*st.speed.Z) / denom
				if remDT > 0 {
					pb.prevPos = pbHit
					pb.pos.X = pbHit.X + pb.speed.X*remDT
					pb.pos.Y = pbHit.Y + pb.speed.Y*remDT
					pb.pos.Z = pbHit.Z + pb.speed.Z*remDT
				}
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

func ballGroundParams(material ui.Material) (restitution, tangRetention, rollFriction float64) {
	switch material {
	case ui.Plumbum:
		return BallBounceRestitutionPlumbum, BallImpactTangentialRetentionPlumbum, BallRollFrictionPlumbum
	default:
		return BallBounceRestitutionStone, BallImpactTangentialRetentionStone, BallRollFrictionStone
	}
}

func (self *Ground) updateRollingBalls(dt float64) {
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || ball.is_carried || ball.in_flight || !ball.rolling {
			continue
		}
		self.stepRollingBall(ball, dt)
	}
}

func (self *Ground) stepRollingBall(ball *Ball, dt float64) {
	if dt <= 0 {
		return
	}
	ball.prevPos = ball.pos

	dhdx, dhdy := self.SlopeAt(ball.pos.X, ball.pos.Y)
	slopeNormSq := 1.0 + dhdx*dhdx + dhdy*dhdy
	axSlope := -self.gravity * BallRollSlopeGravityScale * dhdx / slopeNormSq
	aySlope := -self.gravity * BallRollSlopeGravityScale * dhdy / slopeNormSq
	slopeAccelMag := math.Hypot(axSlope, aySlope)

	_, _, baseRollMu := ballGroundParams(ball.material)
	localFriction := self.FrictionAt(ball.pos.X, ball.pos.Y)
	rollMu := baseRollMu * (localFriction / GroundFriction)
	cosSlope := 1.0 / math.Sqrt(slopeNormSq)
	rollDecelRate := rollMu * self.gravity * cosSlope

	vx := ball.speed.X + axSlope*dt
	vy := ball.speed.Y + aySlope*dt

	viscous := BallRollViscousDrag
	if self.terrain != nil && self.terrain.ObstacleAt(ball.pos.X, ball.pos.Y) != nil {
		viscous += BallRollLiquidDrag
	}
	if viscous > 0 {
		dragFactor := math.Exp(-viscous * dt)
		vx *= dragFactor
		vy *= dragFactor
	}

	horizSpeed := math.Hypot(vx, vy)
	decel := rollDecelRate * dt
	if horizSpeed <= decel {
		if slopeAccelMag <= rollDecelRate {
			ball.speed = ui.Vector{}
			ball.rolling = false
			ball.pos.Z = self.HeightAt(ball.pos.X, ball.pos.Y)
			return
		}
		vx, vy = 0, 0
	} else {
		scale := (horizSpeed - decel) / horizSpeed
		vx *= scale
		vy *= scale
	}

	prevZ := ball.pos.Z
	ball.pos.X += vx * dt
	ball.pos.Y += vy * dt

	hitWall := false
	if ball.pos.X > self.halfSize {
		ball.pos.X = self.halfSize
		vx = -vx * 0.35
		hitWall = true
	} else if ball.pos.X < -self.halfSize {
		ball.pos.X = -self.halfSize
		vx = -vx * 0.35
		hitWall = true
	}
	if ball.pos.Y > self.halfSize {
		ball.pos.Y = self.halfSize
		vy = -vy * 0.35
		hitWall = true
	} else if ball.pos.Y < -self.halfSize {
		ball.pos.Y = -self.halfSize
		vy = -vy * 0.35
		hitWall = true
	}

	ball.pos.Z = self.HeightAt(ball.pos.X, ball.pos.Y)
	vz := (ball.pos.Z - prevZ) / dt
	ball.speed = ui.Vector{X: vx, Y: vy, Z: vz}

	speedAfter := math.Hypot(vx, vy)
	if (speedAfter < BallRollStopSpeed || (hitWall && speedAfter < BallRollStopSpeed*2.0)) && slopeAccelMag <= rollDecelRate {
		ball.speed = ui.Vector{}
		ball.rolling = false
	}
}

func (self *Ground) resolveCatapultHits() {
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || (!ball.in_flight && !ball.rolling) {
			continue
		}
		if !ball.in_flight && ball.rolling {
			rollSpeed := math.Hypot(ball.speed.X, ball.speed.Y)
			if rollSpeed < BallRollHitMinSpeed {
				continue
			}
		}

		// Ensure terrain ridges and bunker walls block shots before reaching a target behind them.
		groundTOI := 1.0
		if ball.in_flight {
			_, groundTOI, _ = self.findGroundImpactT(ball.prevPos, ball.pos)
		}
		bunkerHit, bunkerTOI, _, _, _, _ := self.findBunkerHitT(ball.prevPos, ball.pos, ball.radius, ball.bunkerOwnerID, ball.graceTicks)
		limitTOI := groundTOI
		if bunkerHit && bunkerTOI < limitTOI {
			limitTOI = bunkerTOI
		}

		var bestCata *Catapult
		bestTOI := limitTOI + 1e-9
		var bestHitPos ui.Vector

		var srcBunker *Bunker
		if ball.bunkerOwnerID > 0 {
			srcBunker = self.BunkerByID(ball.bunkerOwnerID)
		}

		for _, cata := range self.catapults {
			if cata == nil || !cata.IsAlive() {
				continue
			}
			if ball.owner == cata && ball.graceTicks > 0 {
				continue
			}
			// Friendly-fire immunity: allied vehicles & captured bunker shells never hit teammates
			if ball.owner != nil && ball.owner != cata && sameFaction(ball.owner, cata) {
				continue
			}
			if srcBunker != nil && srcBunker.IsAlliedWith(cata) {
				continue
			}

			cata.mu.RLock()
			cataPrev := cata.prevPos
			cataCurr := cata.pos
			dirDeg := cata.direction
			aimDeg := cata.aim_direction
			profile := cata.collisionProfile
			cata.mu.RUnlock()

			hit, toi, hitPos := sweptSphereHitVehicle(
				ball.prevPos, ball.pos, ball.radius,
				cataPrev, cataCurr,
				dirDeg, aimDeg,
				profile,
			)
			if hit && toi <= bestTOI {
				bestTOI = toi
				bestCata = cata
				bestHitPos = hitPos
			}
		}

		if bestCata != nil {
			speedSq := ball.speed.X*ball.speed.X + ball.speed.Y*ball.speed.Y + ball.speed.Z*ball.speed.Z
			damage := int(math.Round(0.5 * float64(ball.weight) * speedSq * DamageScale))
			if damage < 1 {
				damage = 1
			}

			bestCata.mu.Lock()
			bestCata.life -= damage
			remainingLife := bestCata.life
			cataName := bestCata.name
			bestCata.mu.Unlock()

			// 砸中战车的石弹和铅弹完好，落于命中点正下方地面（含地堡炮弹，落地后可拾取）
			ball.in_flight = false
			ball.rolling = false
			ball.speed = ui.Vector{}
			if ball.isMortar {
				self.applyMortarSplash(ball, bestHitPos)
			}
			if ball.bunkerOwnerID > 0 {
				clearBunkerBallFlags(ball)
			}
			ball.pos = ui.Vector{
				X: bestHitPos.X,
				Y: bestHitPos.Y,
				Z: self.HeightAt(bestHitPos.X, bestHitPos.Y),
			}
			ball.prevPos = ball.pos
			ball.owner = nil

			glog.Infof("[tick %d] HIT! %s took %d kinetic damage (life=%d)", self.tick, cataName, damage, remainingLife)
			self.recordEvent(FrameEvent{
				Type:   "hit",
				Target: cataName,
				Pos:    toVec3(bestHitPos),
				Damage: damage,
				Detail: materialName(ball.material),
			})
			if remainingLife <= 0 {
				glog.Infof("[tick %d] %s destroyed!", self.tick, cataName)
				self.recordEvent(FrameEvent{
					Type:   "destroy",
					Target: cataName,
					Pos:    toVec3(bestHitPos),
				})
				bestCata.kill()
			}
		}
	}
}

func (self *Ground) resolveGroundImpacts() {
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}
		hit, toi, impactPos := self.findGroundImpactT(ball.prevPos, ball.pos)
		if !hit {
			continue
		}

		ball.pos = impactPos
		ball.prevPos = impactPos

		if ball.isMortar {
			self.applyMortarSplash(ball, impactPos)
		}
		if ball.bunkerOwnerID > 0 {
			clearBunkerBallFlags(ball)
		}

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
					other.rolling = false
				}
			}
		}
		if hitScattered && ball.material == ui.Stone {
			ball.destroyed = true
			ball.in_flight = false
			ball.rolling = false
			ball.speed = ui.Vector{}
			ball.owner = nil
			continue
		}

		self.recordEvent(FrameEvent{
			Type:   "land",
			Pos:    toVec3(impactPos),
			Detail: materialName(ball.material),
		})

		dhdx, dhdy := self.SlopeAt(impactPos.X, impactPos.Y)
		nLen := math.Sqrt(dhdx*dhdx + dhdy*dhdy + 1.0)
		nx, ny, nz := -dhdx/nLen, -dhdy/nLen, 1.0/nLen

		vn := ball.speed.X*nx + ball.speed.Y*ny + ball.speed.Z*nz
		vtx := ball.speed.X - vn*nx
		vty := ball.speed.Y - vn*ny
		vtz := ball.speed.Z - vn*nz

		inLiquid := self.terrain != nil && self.terrain.ObstacleAt(impactPos.X, impactPos.Y) != nil
		remDT := (1.0 - toi) * TickDT
		restitution, tangRetention, _ := ballGroundParams(ball.material)

		// Damped low skip/hop on solid terrain when hitting fast enough
		if !inLiquid && vn < 0 {
			vBounce := -vn * restitution
			if vBounce >= BallMinBounceSpeed && ball.bounces < BallMaxBounces {
				ball.bounces++
				ball.speed = ui.Vector{
					X: vtx*tangRetention + vBounce*nx,
					Y: vty*tangRetention + vBounce*ny,
					Z: vtz*tangRetention + vBounce*nz,
				}
				ball.prevPos = impactPos
				if remDT > 0 {
					ball.pos.X += ball.speed.X * remDT
					ball.pos.Y += ball.speed.Y * remDT
					ball.pos.Z += ball.speed.Z * remDT
					if zGround := self.HeightAt(ball.pos.X, ball.pos.Y); ball.pos.Z < zGround+0.02 {
						ball.pos.Z = zGround + 0.02
					}
				}
				continue
			}
		}

		// Settle onto the terrain surface and roll forward along tangential velocity
		retention := tangRetention
		if inLiquid {
			retention = BallLiquidImpactRetention
		}
		ball.in_flight = false
		ball.owner = nil
		ball.prevPos = impactPos
		ball.pos = impactPos
		ball.speed = ui.Vector{
			X: vtx * retention,
			Y: vty * retention,
			Z: 0,
		}

		horizSpeed := math.Hypot(ball.speed.X, ball.speed.Y)
		if horizSpeed >= BallRollStopSpeed || math.Hypot(dhdx, dhdy) > 0.15 {
			ball.rolling = true
			if remDT > 1e-4 {
				self.stepRollingBall(ball, remDT)
			}
		} else {
			ball.rolling = false
			ball.speed = ui.Vector{}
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

func (self *Catapult) computeAmmoRefillLocked() (addPlumbum int, addStone int) {
	usedW := self.UsedWeight()
	usedS := self.UsedSize()
	totalBalls := len(self.balls)
	curPlumbum := 0
	curStone := 0
	for _, b := range self.balls {
		if b == nil || b.destroyed {
			continue
		}
		if b.material == ui.Plumbum {
			curPlumbum++
		} else {
			curStone++
		}
	}
	if self.load_slot != nil && !self.load_slot.destroyed {
		if self.load_slot.material == ui.Plumbum {
			curPlumbum++
		} else {
			curStone++
		}
	}

	canFit := func(mat ui.Material) bool {
		if totalBalls >= CARTRIDGE_CAPACITY {
			return false
		}
		w, s, _ := BallSpec(mat)
		return usedW+w <= self.capacity_weight && usedS+s <= self.capacity_size
	}
	addOne := func(mat ui.Material) {
		w, s, _ := BallSpec(mat)
		usedW += w
		usedS += s
		totalBalls++
		if mat == ui.Plumbum {
			curPlumbum++
			addPlumbum++
		} else {
			curStone++
			addStone++
		}
	}

	// Phase 1: Ensure balanced baseline (at least InitialPlumbumCount & InitialStoneCount)
	for curPlumbum < InitialPlumbumCount || curStone < InitialStoneCount {
		progressed := false
		if curPlumbum < InitialPlumbumCount && canFit(ui.Plumbum) {
			addOne(ui.Plumbum)
			progressed = true
		}
		if curStone < InitialStoneCount && canFit(ui.Stone) {
			addOne(ui.Stone)
			progressed = true
		}
		if !progressed {
			break
		}
	}

	// Phase 2: Fill remaining capacity to full (balanced mix of plumbum & stone)
	for {
		fitPb := canFit(ui.Plumbum)
		fitSt := canFit(ui.Stone)
		if !fitPb && !fitSt {
			break
		}
		if fitPb && (!fitSt || curPlumbum < curStone) {
			addOne(ui.Plumbum)
		} else {
			addOne(ui.Stone)
		}
	}
	return addPlumbum, addStone
}

func (self *Ground) resolveAmmoPackPickups() {
	for _, pack := range self.ammoPacks {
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
			addPb, addSt := cata.computeAmmoRefillLocked()
			totalAdded := addPb + addSt
			if totalAdded <= 0 {
				// Already at full ammo capacity; leave pack available
				cata.mu.Unlock()
				continue
			}
			cataPos := cata.pos
			for i := 0; i < addPb; i++ {
				cata.balls = append(cata.balls, self.NewBall(ui.Plumbum, cataPos, true))
			}
			for i := 0; i < addSt; i++ {
				cata.balls = append(cata.balls, self.NewBall(ui.Stone, cataPos, true))
			}
			cataName := cata.name
			cata.mu.Unlock()

			pack.consumed = true
			glog.Infof("[tick %d] %s collected ammo pack (+%d plumbum, +%d stone)", self.tick, cataName, addPb, addSt)
			self.recordEvent(FrameEvent{
				Type:   "pickup_ammo",
				Actor:  cataName,
				Pos:    toVec3(pack.pos),
				Damage: totalAdded,
				Detail: fmt.Sprintf("+%dPb +%dSt", addPb, addSt),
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
	// Compact destroyed balls and cap excess grounded ammo so long bunker fights stay fast
	const maxGroundedBalls = 160
	active := self.balls[:0]
	groundedCount := 0
	for _, ball := range self.balls {
		if ball != nil && !ball.destroyed {
			active = append(active, ball)
			if !ball.is_carried && !ball.in_flight {
				groundedCount++
			}
		}
	}
	if groundedCount > maxGroundedBalls {
		toDrop := groundedCount - maxGroundedBalls
		pruned := active[:0]
		for _, ball := range active {
			if toDrop > 0 && !ball.is_carried && !ball.in_flight {
				ball.destroyed = true
				toDrop--
				continue
			}
			pruned = append(pruned, ball)
		}
		active = pruned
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

	// Compact consumed ammo packs and periodically respawn new ones
	activeAmmoPacks := self.ammoPacks[:0]
	for _, pack := range self.ammoPacks {
		if pack != nil && !pack.consumed {
			activeAmmoPacks = append(activeAmmoPacks, pack)
		}
	}
	self.ammoPacks = activeAmmoPacks
	if self.ammoPacksEnabled && self.ammoPackRespawnTicks > 0 &&
		self.tick > 0 && self.tick%self.ammoPackRespawnTicks == 0 &&
		len(self.ammoPacks) < self.ammoPackMax {
		self.spawnRandomAmmoPack()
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
