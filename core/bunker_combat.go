package core

import (
	"fmt"
	"math"

	"slingo/glog"
	"slingo/ui"
)

// resolveBunkerVehicleCollisions pushes alive catapults out of intact bunker structural segments
// (walls, gates, interior baffles, core) so tanks smoothly slide along concrete barriers
// while being able to drive freely through breached gates and under the elevated roof canopy.
func (self *Ground) resolveBunkerVehicleCollisions() {
	if len(self.bunkers) == 0 {
		return
	}

	for _, cata := range self.catapults {
		if cata == nil || !cata.IsAlive() {
			continue
		}

		cata.mu.Lock()
		r := cata.collisionProfile.MoveRadius
		if r <= 0 {
			r = cata.radius
		}

		// Two solver passes handle corners cleanly without jitter
		for pass := 0; pass < 2; pass++ {
			pushed := false
			for _, bunker := range self.bunkers {
				if bunker == nil {
					continue
				}
				// Broad-phase check
				broadLimit := bunker.HalfSize + r + 2.0
				if math.Abs(cata.pos.X-bunker.Center.X) > broadLimit || math.Abs(cata.pos.Y-bunker.Center.Y) > broadLimit {
					continue
				}

				for _, seg := range bunker.Segments {
					if seg == nil || seg.Destroyed || !seg.BlocksMove {
						continue
					}
					if seg.Kind == BunkerSegGate && (seg.GateOpen || seg.GateOpenRatio > 0.35) {
						continue
					}
					closestX := clampFloat(cata.pos.X, seg.MinX, seg.MaxX)
					closestY := clampFloat(cata.pos.Y, seg.MinY, seg.MaxY)
					dx := cata.pos.X - closestX
					dy := cata.pos.Y - closestY
					distSq := dx*dx + dy*dy
					if distSq >= r*r {
						continue
					}

					var nx, ny, pen float64
					if distSq > 1e-9 {
						dist := math.Sqrt(distSq)
						nx = dx / dist
						ny = dy / dist
						pen = r - dist
					} else {
						// Center is inside the box; push out along shortest face
						dLeft := cata.pos.X - seg.MinX
						dRight := seg.MaxX - cata.pos.X
						dBot := cata.pos.Y - seg.MinY
						dTop := seg.MaxY - cata.pos.Y
						minD := dLeft
						nx, ny = -1, 0
						if dRight < minD {
							minD = dRight
							nx, ny = 1, 0
						}
						if dBot < minD {
							minD = dBot
							nx, ny = 0, -1
						}
						if dTop < minD {
							minD = dTop
							nx, ny = 0, 1
						}
						pen = minD + r
					}

					cata.pos.X = clampFloat(cata.pos.X+nx*pen, -self.halfSize, self.halfSize)
					cata.pos.Y = clampFloat(cata.pos.Y+ny*pen, -self.halfSize, self.halfSize)
					cata.pos.Z = self.HeightAt(cata.pos.X, cata.pos.Y)

					// Damp inward velocity component so tank slides cleanly along walls
					dirRad := cata.direction * math.Pi / 180.0
					cosd := math.Cos(dirRad)
					sind := math.Sin(dirRad)
					v := (cata.left_speed_scalar + cata.right_speed_scalar) / 2.0
					omega := (cata.right_speed_scalar - cata.left_speed_scalar) / WheelBase
					vn := v * (cosd*nx + sind*ny)
					if vn < 0 {
						v -= vn * (cosd*nx + sind*ny)
						v *= 0.85
						applyVehicleSpeedsLocked(cata, v, omega*0.7, cosd, sind)
					}
					pushed = true
				}
			}
			if !pushed {
				break
			}
		}

		// Keep carried ammo synced with resolved vehicle position
		syncCarriedBallsLocked(cata)
		cata.mu.Unlock()
	}
}

// segmentBlockedByBunker checks whether a 3D line segment from a to b intersects any intact
// bunker structural segment (used for line-of-sight checks by autocannons and lasers).
func (self *Ground) segmentBlockedByBunker(a, b ui.Vector) bool {
	for _, bunker := range self.bunkers {
		if bunker == nil {
			continue
		}
		for _, seg := range bunker.Segments {
			if seg == nil || seg.Destroyed || seg.Kind == BunkerSegCore {
				continue
			}
			if seg.Kind == BunkerSegGate && (seg.GateOpen || seg.GateOpenRatio > 0.5) {
				continue
			}
			c := seg.Center()
			h := seg.HalfExtents()
			la := ui.Vector{X: a.X - c.X, Y: a.Y - c.Y, Z: a.Z - c.Z}
			lb := ui.Vector{X: b.X - c.X, Y: b.Y - c.Y, Z: b.Z - c.Z}
			if hit, tEnter, _ := segmentAABBIntersect(la, lb, h); hit && tEnter > 0.02 && tEnter < 0.98 {
				return true
			}
		}
	}
	return false
}

// findBunkerHitT tests a swept sphere segment against all intact bunker segments and alive turrets.
func (self *Ground) findBunkerHitT(prevPos, currPos ui.Vector, radius float64, bunkerOwnerID int, graceTicks int) (bool, float64, ui.Vector, *Bunker, *BunkerSegment, *BunkerTurret) {
	if len(self.bunkers) == 0 {
		return false, 2.0, ui.Vector{}, nil, nil, nil
	}

	bestTOI := 2.0
	var bestPos ui.Vector
	var bestBunker *Bunker
	var bestSeg *BunkerSegment
	var bestTurret *BunkerTurret

	for _, bunker := range self.bunkers {
		if bunker == nil {
			continue
		}
		if bunkerOwnerID == bunker.ID && graceTicks > 0 {
			continue
		}

		// Test turrets (elevated cylindrical/box hitbox)
		for _, turret := range bunker.Turrets {
			if turret == nil || !turret.Alive {
				continue
			}
			h := ui.Vector{
				X: turret.Radius + radius,
				Y: turret.Radius + radius,
				Z: 1.8 + radius,
			}
			la := ui.Vector{X: prevPos.X - turret.Pos.X, Y: prevPos.Y - turret.Pos.Y, Z: prevPos.Z - turret.Pos.Z}
			lb := ui.Vector{X: currPos.X - turret.Pos.X, Y: currPos.Y - turret.Pos.Y, Z: currPos.Z - turret.Pos.Z}
			if hit, tEnter, _ := segmentAABBIntersect(la, lb, h); hit && tEnter < bestTOI {
				bestTOI = tEnter
				bestPos = lerpVec3(prevPos, currPos, tEnter)
				bestBunker = bunker
				bestSeg = nil
				bestTurret = turret
			}
		}

		// Test structural segments
		for _, seg := range bunker.Segments {
			if seg == nil || seg.Destroyed {
				continue
			}
			if seg.Kind == BunkerSegGate && (seg.GateOpen || seg.GateOpenRatio > 0.5) {
				continue
			}
			c := seg.Center()
			h := seg.HalfExtents()
			h.X += radius
			h.Y += radius
			h.Z += radius
			la := ui.Vector{X: prevPos.X - c.X, Y: prevPos.Y - c.Y, Z: prevPos.Z - c.Z}
			lb := ui.Vector{X: currPos.X - c.X, Y: currPos.Y - c.Y, Z: currPos.Z - c.Z}
			if hit, tEnter, _ := segmentAABBIntersect(la, lb, h); hit && tEnter < bestTOI {
				bestTOI = tEnter
				bestPos = lerpVec3(prevPos, currPos, tEnter)
				bestBunker = bunker
				bestSeg = seg
				bestTurret = nil
			}
		}
	}

	if bestBunker == nil {
		return false, 2.0, ui.Vector{}, nil, nil, nil
	}
	return true, bestTOI, bestPos, bestBunker, bestSeg, bestTurret
}

// resolveBunkerProjectileHits handles in-flight balls striking bunker walls, gates, roofs, turrets, and cores.
func (self *Ground) resolveBunkerProjectileHits() {
	if len(self.bunkers) == 0 {
		return
	}

	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || !ball.in_flight {
			continue
		}

		_, groundTOI, _ := self.findGroundImpactT(ball.prevPos, ball.pos)
		hit, toi, hitPos, bunker, seg, turret := self.findBunkerHitT(
			ball.prevPos, ball.pos, ball.radius, ball.bunkerOwnerID, ball.graceTicks,
		)
		if !hit || toi > groundTOI+1e-9 {
			continue
		}

		// Compute kinetic impact damage
		speedSq := ball.speed.X*ball.speed.X + ball.speed.Y*ball.speed.Y + ball.speed.Z*ball.speed.Z
		damage := int(math.Round(0.5 * float64(ball.weight) * speedSq * DamageScale))
		if damage < 4 {
			damage = 4
		}

		attackerName := ""
		attacker := ball.owner
		if attacker != nil {
			attacker.mu.RLock()
			attackerName = attacker.name
			attacker.mu.RUnlock()
		}

		// Friendly-fire guard: bunker shells and allied vehicles do not damage their own bunker
		isFriendlyShot := ball.bunkerOwnerID == bunker.ID
		if !isFriendlyShot && ball.owner != nil && bunker.IsAlliedWith(ball.owner) {
			isFriendlyShot = true
		}
		if !isFriendlyShot && ball.bunkerOwnerID > 0 {
			if srcBunker := self.BunkerByID(ball.bunkerOwnerID); srcBunker != nil && srcBunker.Captured && bunker.Captured && srcBunker.FactionKey() == bunker.FactionKey() {
				isFriendlyShot = true
			}
		}

		if !isFriendlyShot {
			if turret != nil {
				turret.HP -= damage
				if turret.HP <= 0 {
					turret.HP = 0
					turret.Alive = false
					glog.Infof("[tick %d] %s destroyed bunker turret %s (%s)", self.tick, attackerName, turret.ID, turret.Kind)
					self.recordEvent(FrameEvent{
						Type:   "bunker_turret_destroy",
						Actor:  attackerName,
						Target: fmt.Sprintf("%s:%s", bunker.Name, turret.Kind),
						Pos:    toVec3(hitPos),
						Damage: damage,
						Detail: string(turret.Kind),
					})
				} else {
					self.recordEvent(FrameEvent{
						Type:   "bunker_hit",
						Actor:  attackerName,
						Target: fmt.Sprintf("%s:%s", bunker.Name, turret.Kind),
						Pos:    toVec3(hitPos),
						Damage: damage,
						Detail: string(turret.Kind),
					})
				}
			} else if seg != nil {
				appliedDmg := damage
				if seg.Kind == BunkerSegRoof {
					// Heavy overhead canopy deflects/absorbs most high-angle bombardment
					appliedDmg = int(math.Max(1, float64(damage)*0.15))
				}
				seg.HP -= appliedDmg
				if seg.HP <= 0 {
					if seg.Kind == BunkerSegCore {
						self.onBunkerCoreCaptured(bunker, seg, attacker, attackerName, hitPos)
					} else {
						seg.HP = 0
						seg.Destroyed = true
						glog.Infof("[tick %d] %s breached %s %s (%s)!", self.tick, attackerName, bunker.Name, seg.Kind, seg.ID)
						self.recordEvent(FrameEvent{
							Type:   "bunker_breach",
							Actor:  attackerName,
							Target: bunker.Name,
							Pos:    toVec3(hitPos),
							Damage: appliedDmg,
							Detail: string(seg.Kind),
						})
					}
				} else {
					self.recordEvent(FrameEvent{
						Type:   "bunker_hit",
						Actor:  attackerName,
						Target: bunker.Name,
						Pos:    toVec3(hitPos),
						Damage: appliedDmg,
						Detail: string(seg.Kind),
					})
				}
			}
		}

		// Handle mortar splash if a mortar hit a structure
		if ball.isMortar {
			self.applyMortarSplash(ball, hitPos)
		}

		// Stop the projectile: player stones shatter on concrete; plumbum and bunker-fired shells drop intact nearby
		wasBunkerBall := ball.bunkerOwnerID > 0
		ball.in_flight = false
		ball.rolling = false
		ball.speed = ui.Vector{}
		ball.owner = nil
		if wasBunkerBall {
			clearBunkerBallFlags(ball)
		}
		if !wasBunkerBall && ball.material == ui.Stone {
			ball.destroyed = true
			ball.pos = hitPos
			ball.prevPos = hitPos
		} else {
			// Step back slightly along trajectory so the round lands outside the concrete wall
			dropPos := lerpVec3(ball.prevPos, hitPos, 0.85)
			dropPos.Z = self.HeightAt(dropPos.X, dropPos.Y)
			ball.pos = dropPos
			ball.prevPos = dropPos
		}
	}
}

// clearBunkerBallFlags converts a landed or stopped bunker-fired shell into a normal
// pickable ammo round so players can forage and fire it back at bunkers without friendly-fire
// guards or repeated mortar splashes.
func clearBunkerBallFlags(ball *Ball) {
	if ball == nil {
		return
	}
	ball.bunkerOwnerID = 0
	ball.isMortar = false
	ball.splashRadius = 0
	ball.splashDamage = 0
	ball.isInterceptor = false
	w, s, r := BallSpec(ball.material)
	ball.weight = w
	ball.size = s
	ball.radius = r
}

func (self *Ground) onBunkerCoreCaptured(bunker *Bunker, coreSeg *BunkerSegment, attacker *Catapult, attackerName string, hitPos ui.Vector) {
	ownerName := attackerName
	ownerPlayerID := ""
	if attacker != nil {
		oName, oPID := attacker.OwnerIdentity()
		if oName != "" {
			ownerName = oName
		}
		ownerPlayerID = oPID
	}

	// If no valid attacker (e.g. stray unowned shell), fall back to permanent destruction
	if ownerName == "" && ownerPlayerID == "" {
		if coreSeg != nil {
			coreSeg.HP = 0
			coreSeg.Destroyed = true
		}
		bunker.Destroyed = true
		bunker.Captured = false
		bunker.OwnerName = ""
		bunker.OwnerPlayerID = ""
		for _, turret := range bunker.Turrets {
			if turret != nil {
				turret.Alive = false
				turret.HP = 0
			}
		}
		self.recordEvent(FrameEvent{
			Type:   "bunker_destroyed",
			Actor:  attackerName,
			Target: bunker.Name,
			Pos:    toVec3(hitPos),
			Detail: "core destroyed",
		})
		return
	}

	bunker.Destroyed = false
	bunker.Captured = true
	bunker.OwnerName = ownerName
	bunker.OwnerPlayerID = ownerPlayerID
	bunker.DestroyedBy = ownerName
	bunker.CaptureCount++
	bunker.DeployCooldownRemain = 0

	// Reload & restore the central reactor core under the new owner's control
	if coreSeg != nil {
		coreSeg.Destroyed = false
		coreSeg.HP = coreSeg.MaxHP
	}

	// Restore ALL defensive turrets (mortars, autocannons, interceptors, lasers) to full operational HP
	for i, turret := range bunker.Turrets {
		if turret != nil {
			turret.Alive = true
			turret.HP = turret.MaxHP
			turret.BurstRemain = 0
			turret.CooldownRemain = 8 + (i*3)%12
		}
	}

	// Scatter high-value loot & grant conqueror buff on first capture (prevents repeat-capture farming)
	if bunker.CaptureCount == 1 {
		lootR := 8.5
		for i := 0; i < 4; i++ {
			ang := float64(i)*(math.Pi/2.0) + math.Pi/4.0
			px := bunker.Center.X + lootR*math.Cos(ang)
			py := bunker.Center.Y + lootR*math.Sin(ang)
			self.SpawnEnergyPack(ui.Vector{X: px, Y: py}, 45)
		}
		for i := 0; i < 6; i++ {
			ang := float64(i) * (2.0 * math.Pi / 6.0)
			px := bunker.Center.X + (lootR+2.5)*math.Cos(ang)
			py := bunker.Center.Y + (lootR+2.5)*math.Sin(ang)
			self.NewBall(ui.Plumbum, ui.Vector{X: px, Y: py}, false)
		}

		if attacker != nil && attacker.IsAlive() {
			attacker.mu.Lock()
			attacker.max_life += BunkerRewardMaxLifeBonus
			attacker.life += BunkerRewardHealAmount
			if attacker.life > attacker.max_life {
				attacker.life = attacker.max_life
			}
			attacker.capacity_energy += BunkerRewardMaxEnergyBonus
			attacker.energy += BunkerRewardEnergyRefill
			if attacker.energy > attacker.capacity_energy {
				attacker.energy = attacker.capacity_energy
			}
			attacker.mu.Unlock()
		}
	}

	glog.Infof("[tick %d] BUNKER CAPTURED! %s took control of %s (core & all %d turrets restored!)",
		self.tick, ownerName, bunker.Name, len(bunker.Turrets))
	self.recordEvent(FrameEvent{
		Type:   "bunker_captured",
		Actor:  ownerName,
		Target: bunker.Name,
		Pos:    toVec3(hitPos),
		Detail: fmt.Sprintf("captured by %s", ownerName),
	})
}

func (self *Ground) applyMortarSplash(ball *Ball, impactPos ui.Vector) {
	if ball == nil || !ball.isMortar || ball.splashRadius <= 0 || ball.splashDamage <= 0 {
		return
	}
	self.recordEvent(FrameEvent{
		Type:   "bunker_mortar_impact",
		Pos:    toVec3(impactPos),
		Damage: ball.splashDamage,
		Detail: fmt.Sprintf("r=%.1f", ball.splashRadius),
	})

	srcBunker := self.BunkerByID(ball.bunkerOwnerID)

	for _, cata := range self.catapults {
		if cata == nil || !cata.IsAlive() {
			continue
		}
		// Never splash-damage the bunker's own owner or allied vehicles
		if srcBunker != nil && srcBunker.IsAlliedWith(cata) {
			continue
		}
		cata.mu.RLock()
		cPos := cata.pos
		cata.mu.RUnlock()

		dist := math.Hypot(cPos.X-impactPos.X, cPos.Y-impactPos.Y)
		if dist > ball.splashRadius {
			continue
		}
		falloff := 1.0 - (dist/ball.splashRadius)*0.65
		dmg := int(math.Round(float64(ball.splashDamage) * falloff))
		if dmg < 3 {
			dmg = 3
		}

		cata.mu.Lock()
		cata.life -= dmg
		remaining := cata.life
		cName := cata.name
		cata.mu.Unlock()

		self.recordEvent(FrameEvent{
			Type:   "hit",
			Actor:  "bunker-mortar",
			Target: cName,
			Pos:    toVec3(cPos),
			Damage: dmg,
			Detail: "mortar_splash",
		})
		if remaining <= 0 {
			self.recordEvent(FrameEvent{
				Type:   "destroy",
				Actor:  "bunker-mortar",
				Target: cName,
				Pos:    toVec3(cPos),
			})
			cata.kill()
		}
	}
}

// updateBunkers runs automated defense AI for all active bunkers and updates transient telegraphs/beams.
func (self *Ground) updateBunkers() {
	// 1. Decay transient laser beams
	keptBeams := self.bunkerLaserBeams[:0]
	for _, beam := range self.bunkerLaserBeams {
		if beam == nil {
			continue
		}
		beam.TTL--
		if beam.TTL > 0 {
			keptBeams = append(keptBeams, beam)
		}
	}
	self.bunkerLaserBeams = keptBeams

	// 2. Decay or prune mortar landing warnings when the associated mortar ball finishes flight
	inFlightIDs := make(map[int]bool, len(self.balls))
	for _, b := range self.balls {
		if b != nil && !b.destroyed && b.in_flight {
			inFlightIDs[b.id] = true
		}
	}
	keptWarnings := self.mortarWarnings[:0]
	for _, w := range self.mortarWarnings {
		if w == nil {
			continue
		}
		w.TTL--
		if w.TTL > 0 && inFlightIDs[w.BallID] {
			keptWarnings = append(keptWarnings, w)
		}
	}
	self.mortarWarnings = keptWarnings

	if len(self.bunkers) == 0 {
		return
	}

	// Snapshot alive catapult positions for turret targeting
	type targetInfo struct {
		cata *Catapult
		pos  ui.Vector
		vel  ui.Vector
		name string
	}
	targets := make([]targetInfo, 0, len(self.catapults))
	for _, c := range self.catapults {
		if c == nil || !c.IsAlive() {
			continue
		}
		c.mu.RLock()
		vx := (c.left_wheel_speed.X + c.right_wheel_speed.X) * 0.5
		vy := (c.left_wheel_speed.Y + c.right_wheel_speed.Y) * 0.5
		targets = append(targets, targetInfo{
			cata: c,
			pos:  c.pos,
			vel:  ui.Vector{X: vx, Y: vy, Z: 0},
			name: c.name,
		})
		c.mu.RUnlock()
	}

	for _, bunker := range self.bunkers {
		if bunker == nil || bunker.Destroyed {
			continue
		}
		if bunker.DeployCooldownRemain > 0 {
			bunker.DeployCooldownRemain--
		}
		if bunker.RepairCooldownRemain > 0 {
			bunker.RepairCooldownRemain--
		}
		// Auto-open captured blast gates whenever an allied vehicle approaches
		for _, seg := range bunker.Segments {
			if seg == nil || seg.Kind != BunkerSegGate {
				continue
			}
			if seg.Destroyed || !bunker.Captured {
				seg.GateOpen = false
				seg.GateOpenRatio = 0
				continue
			}
			gateCenter := seg.Center()
			allyNear := false
			for i := range targets {
				t := &targets[i]
				if !bunker.IsAlliedWith(t.cata) {
					continue
				}
				if math.Hypot(t.pos.X-gateCenter.X, t.pos.Y-gateCenter.Y) <= BunkerGateAutoOpenRadius {
					allyNear = true
					break
				}
			}
			seg.GateOpen = allyNear
			if allyNear {
				seg.GateOpenRatio = math.Min(1.0, seg.GateOpenRatio+0.18)
			} else {
				seg.GateOpenRatio = math.Max(0.0, seg.GateOpenRatio-0.14)
			}
		}
		for _, turret := range bunker.Turrets {
			if turret == nil || !turret.Alive {
				continue
			}

			// Handle ongoing autocannon burst
			if turret.Kind == TurretAutocannon && turret.BurstRemain > 0 {
				if turret.CooldownRemain > 0 {
					turret.CooldownRemain--
					continue
				}
				self.fireAutocannonRound(bunker, turret, turret.BurstTarget)
				turret.BurstRemain--
				if turret.BurstRemain > 0 {
					turret.CooldownRemain = 4
				} else {
					turret.CooldownRemain = turret.CooldownTicks
				}
				continue
			}

			if turret.CooldownRemain > 0 {
				turret.CooldownRemain--
				continue
			}

			switch turret.Kind {
			case TurretMortar:
				var best *targetInfo
				bestDist := math.Inf(1)
				for i := range targets {
					t := &targets[i]
					if bunker.IsAlliedWith(t.cata) {
						continue
					}
					d := math.Hypot(t.pos.X-turret.Pos.X, t.pos.Y-turret.Pos.Y)
					if d >= turret.RangeMin && d <= turret.RangeMax && d < bestDist {
						bestDist = d
						best = t
					}
				}
				if best != nil {
					// Slight predictive lead for moving targets
					leadPos := ui.Vector{
						X: clampFloat(best.pos.X+best.vel.X*1.1, -self.halfSize+4, self.halfSize-4),
						Y: clampFloat(best.pos.Y+best.vel.Y*1.1, -self.halfSize+4, self.halfSize-4),
					}
					leadPos.Z = self.HeightAt(leadPos.X, leadPos.Y)
					self.fireBunkerMortar(bunker, turret, leadPos)
					turret.CooldownRemain = turret.CooldownTicks
				} else if bunker.Captured {
					// If no enemy vehicle is in range, engage enemy bunker turrets within weapon range
					if enemyTurPos, ok := self.findEnemyBunkerTurretTarget(bunker, turret, false); ok {
						self.fireBunkerMortar(bunker, turret, enemyTurPos)
						turret.CooldownRemain = turret.CooldownTicks
					}
				}

			case TurretAutocannon:
				var best *targetInfo
				bestDist := math.Inf(1)
				for i := range targets {
					t := &targets[i]
					if bunker.IsAlliedWith(t.cata) {
						continue
					}
					d := math.Hypot(t.pos.X-turret.Pos.X, t.pos.Y-turret.Pos.Y)
					if d < turret.RangeMin || d > turret.RangeMax || d >= bestDist {
						continue
					}
					aimPt := ui.Vector{X: t.pos.X, Y: t.pos.Y, Z: t.pos.Z + 1.4}
					if self.segmentBlockedByBunker(turret.Pos, aimPt) {
						continue
					}
					bestDist = d
					best = t
				}
				if best != nil {
					aimPt := ui.Vector{
						X: best.pos.X + best.vel.X*0.35,
						Y: best.pos.Y + best.vel.Y*0.35,
						Z: best.pos.Z + 1.3,
					}
					turret.BurstTarget = aimPt
					self.fireAutocannonRound(bunker, turret, aimPt)
					turret.BurstRemain = 2 // 3 rounds total per burst
					turret.CooldownRemain = 4
				} else if bunker.Captured {
					if enemyTurPos, ok := self.findEnemyBunkerTurretTarget(bunker, turret, true); ok {
						turret.BurstTarget = enemyTurPos
						self.fireAutocannonRound(bunker, turret, enemyTurPos)
						turret.BurstRemain = 2
						turret.CooldownRemain = 4
					}
				}

			case TurretInterceptor:
				if self.tryFireInterceptor(bunker, turret) {
					turret.CooldownRemain = turret.CooldownTicks
				}

			case TurretLaser:
				var best *targetInfo
				bestDist := math.Inf(1)
				for i := range targets {
					t := &targets[i]
					if bunker.IsAlliedWith(t.cata) {
						continue
					}
					d := math.Hypot(t.pos.X-turret.Pos.X, t.pos.Y-turret.Pos.Y)
					if d < turret.RangeMin || d > turret.RangeMax || d >= bestDist {
						continue
					}
					aimPt := ui.Vector{X: t.pos.X, Y: t.pos.Y, Z: t.pos.Z + 1.5}
					if self.segmentBlockedByBunker(turret.Pos, aimPt) {
						continue
					}
					bestDist = d
					best = t
				}
				if best != nil {
					self.fireBunkerLaser(bunker, turret, best.cata, best.pos, best.name)
					turret.CooldownRemain = turret.CooldownTicks
				}
			}
		}
	}
}

// findEnemyBunkerTurretTarget searches for an alive turret on an opposing bunker within weapon range
// (used by captured bunkers when no enemy vehicles are in range).
func (self *Ground) findEnemyBunkerTurretTarget(srcBunker *Bunker, srcTurret *BunkerTurret, requireLOS bool) (ui.Vector, bool) {
	if srcBunker == nil || !srcBunker.Captured || srcTurret == nil {
		return ui.Vector{}, false
	}
	srcKey := srcBunker.FactionKey()
	var bestPos ui.Vector
	bestDist := math.Inf(1)
	found := false

	for _, other := range self.bunkers {
		if other == nil || other == srcBunker || other.Destroyed {
			continue
		}
		if other.Captured && other.FactionKey() == srcKey {
			continue
		}
		for _, ot := range other.Turrets {
			if ot == nil || !ot.Alive {
				continue
			}
			d := math.Hypot(ot.Pos.X-srcTurret.Pos.X, ot.Pos.Y-srcTurret.Pos.Y)
			if d < srcTurret.RangeMin || d > srcTurret.RangeMax || d >= bestDist {
				continue
			}
			if requireLOS && self.segmentBlockedByBunker(srcTurret.Pos, ot.Pos) {
				continue
			}
			bestDist = d
			bestPos = ot.Pos
			found = true
		}
	}
	return bestPos, found
}

func (self *Ground) fireBunkerMortar(bunker *Bunker, turret *BunkerTurret, target ui.Vector) {
	dx := target.X - turret.Pos.X
	dy := target.Y - turret.Pos.Y
	r := math.Hypot(dx, dy)
	if r < 1.0 {
		return
	}
	dz := target.Z - turret.Pos.Z
	bearing := normalizeAngle(math.Atan2(dy, dx) * 180.0 / math.Pi)
	elevDeg := 60.0
	if r > 150.0 {
		elevDeg = 52.0
	}
	elevRad := elevDeg * math.Pi / 180.0
	cosE := math.Cos(elevRad)
	sinE := math.Sin(elevRad)
	denom := 2.0 * cosE * cosE * (r*math.Tan(elevRad) - dz)
	if denom <= 0.1 {
		return
	}
	v := math.Sqrt(self.gravity * r * r / denom)
	// First-order aerodynamic drag compensation
	tEst := r / (v * cosE)
	v *= 1.0 + 0.30*self.air_drag*tEst
	if v > MaxFireSpeed {
		v = MaxFireSpeed
	}

	turret.AimDirection = bearing
	turret.AimElevation = elevDeg

	dirRad := bearing * math.Pi / 180.0
	ball := self.NewBall(ui.Plumbum, turret.Pos, false)
	ball.pos = turret.Pos
	ball.prevPos = turret.Pos
	ball.in_flight = true
	ball.bunkerOwnerID = bunker.ID
	ball.graceTicks = 6
	ball.isMortar = true
	ball.splashRadius = BunkerMortarSplashRadius
	ball.splashDamage = BunkerMortarSplashDamage
	ball.weight = 30
	ball.radius = 0.55
	ball.speed = ui.Vector{
		X: v * cosE * math.Cos(dirRad),
		Y: v * cosE * math.Sin(dirRad),
		Z: v * sinE,
	}

	ttl := int(math.Ceil(tEst/TickDT)) + 12
	if ttl < 15 {
		ttl = 15
	}
	self.mortarWarnings = append(self.mortarWarnings, &MortarWarning{
		ID:       ball.id,
		BunkerID: bunker.ID,
		BallID:   ball.id,
		Pos:      target,
		Radius:   BunkerMortarSplashRadius,
		TTL:      ttl,
	})
	self.recordEvent(FrameEvent{
		Type:      "bunker_fire",
		Actor:     bunker.Name,
		Pos:       toVec3(turret.Pos),
		Direction: bearing,
		Detail:    string(TurretMortar),
	})
}

func (self *Ground) fireAutocannonRound(bunker *Bunker, turret *BunkerTurret, target ui.Vector) {
	dx := target.X - turret.Pos.X
	dy := target.Y - turret.Pos.Y
	r := math.Hypot(dx, dy)
	if r < 1.0 {
		return
	}
	dz := target.Z - turret.Pos.Z
	bearing := normalizeAngle(math.Atan2(dy, dx) * 180.0 / math.Pi)

	speed := 66.0
	tEst := r / speed
	// Compute shallow ballistic elevation to hit target at distance r and height delta dz
	vz := (dz + 0.5*self.gravity*tEst*tEst) / tEst
	vh := r / tEst
	elevRad := math.Atan2(vz, vh)
	elevDeg := clampFloat(elevRad*180.0/math.Pi, -18.0, 35.0)
	elevRad = elevDeg * math.Pi / 180.0

	turret.AimDirection = bearing
	turret.AimElevation = elevDeg

	dirRad := bearing * math.Pi / 180.0
	ball := self.NewBall(ui.Stone, turret.Pos, false)
	ball.pos = turret.Pos
	ball.prevPos = turret.Pos
	ball.in_flight = true
	ball.bunkerOwnerID = bunker.ID
	ball.graceTicks = 4
	ball.weight = 6
	ball.radius = 0.35
	ball.speed = ui.Vector{
		X: speed * math.Cos(elevRad) * math.Cos(dirRad),
		Y: speed * math.Cos(elevRad) * math.Sin(dirRad),
		Z: speed * math.Sin(elevRad),
	}

	self.recordEvent(FrameEvent{
		Type:      "bunker_fire",
		Actor:     bunker.Name,
		Pos:       toVec3(turret.Pos),
		Direction: bearing,
		Detail:    string(TurretAutocannon),
	})
}

func (self *Ground) tryFireInterceptor(bunker *Bunker, turret *BunkerTurret) bool {
	var bestBall *Ball
	bestDist := math.Inf(1)

	for _, b := range self.balls {
		if b == nil || b.destroyed || !b.in_flight || b.bunkerOwnerID == bunker.ID || b.isInterceptor {
			continue
		}
		// Do not shoot down shells fired by our own owner or allied vehicles
		if b.owner != nil && bunker.IsAlliedWith(b.owner) {
			continue
		}
		if b.bunkerOwnerID > 0 {
			if srcB := self.BunkerByID(b.bunkerOwnerID); srcB != nil && srcB.Captured && bunker.Captured && srcB.FactionKey() == bunker.FactionKey() {
				continue
			}
		}
		// Only intercept shells that are approaching this bunker
		distNow := math.Hypot(b.pos.X-bunker.Center.X, b.pos.Y-bunker.Center.Y)
		if distNow > turret.RangeMax || distNow < turret.RangeMin {
			continue
		}
		futureX := b.pos.X + b.speed.X*0.5
		futureY := b.pos.Y + b.speed.Y*0.5
		distFuture := math.Hypot(futureX-bunker.Center.X, futureY-bunker.Center.Y)
		if distFuture >= distNow-1.0 {
			continue
		}
		if distNow < bestDist {
			bestDist = distNow
			bestBall = b
		}
	}

	if bestBall == nil {
		return false
	}

	// Predict intercept position ~0.4s ahead
	tLead := clampFloat(bestDist/72.0, 0.15, 0.75)
	pred := ui.Vector{
		X: bestBall.pos.X + bestBall.speed.X*tLead,
		Y: bestBall.pos.Y + bestBall.speed.Y*tLead,
		Z: bestBall.pos.Z + bestBall.speed.Z*tLead - 0.5*self.gravity*tLead*tLead,
	}
	if pred.Z < bunker.Center.Z+2.0 {
		pred.Z = bunker.Center.Z + 2.0
	}

	dx := pred.X - turret.Pos.X
	dy := pred.Y - turret.Pos.Y
	dz := pred.Z - turret.Pos.Z
	dist3 := math.Sqrt(dx*dx + dy*dy + dz*dz)
	if dist3 < 1.0 {
		return false
	}
	speed := 74.0
	bearing := normalizeAngle(math.Atan2(dy, dx) * 180.0 / math.Pi)
	elevDeg := math.Atan2(dz, math.Hypot(dx, dy)) * 180.0 / math.Pi
	turret.AimDirection = bearing
	turret.AimElevation = elevDeg

	// Compensate slightly for gravity over tLead
	vz := (dz + 0.5*self.gravity*tLead*tLead) / tLead
	vx := dx / tLead
	vy := dy / tLead
	vMag := math.Sqrt(vx*vx + vy*vy + vz*vz)
	if vMag > speed {
		scale := speed / vMag
		vx *= scale
		vy *= scale
		vz *= scale
	}

	inter := self.NewBall(ui.Stone, turret.Pos, false)
	inter.pos = turret.Pos
	inter.prevPos = turret.Pos
	inter.in_flight = true
	inter.bunkerOwnerID = bunker.ID
	inter.isInterceptor = true
	inter.graceTicks = 3
	inter.weight = 8
	inter.radius = 0.85 // generous proximity-fuse intercept envelope
	inter.speed = ui.Vector{X: vx, Y: vy, Z: vz}

	self.recordEvent(FrameEvent{
		Type:      "bunker_fire",
		Actor:     bunker.Name,
		Pos:       toVec3(turret.Pos),
		Direction: bearing,
		Detail:    string(TurretInterceptor),
	})
	return true
}

func (self *Ground) fireBunkerLaser(bunker *Bunker, turret *BunkerTurret, target *Catapult, targetPos ui.Vector, targetName string) {
	aimPt := ui.Vector{X: targetPos.X, Y: targetPos.Y, Z: targetPos.Z + 1.5}
	dx := aimPt.X - turret.Pos.X
	dy := aimPt.Y - turret.Pos.Y
	dz := aimPt.Z - turret.Pos.Z
	bearing := normalizeAngle(math.Atan2(dy, dx) * 180.0 / math.Pi)
	elevDeg := math.Atan2(dz, math.Hypot(dx, dy)) * 180.0 / math.Pi
	turret.AimDirection = bearing
	turret.AimElevation = elevDeg

	dmg := BunkerLaserDamage
	target.mu.Lock()
	target.life -= dmg
	remaining := target.life
	target.mu.Unlock()

	self.bunkerLaserBeams = append(self.bunkerLaserBeams, &BunkerLaserBeam{
		BunkerID:      bunker.ID,
		TurretID:      turret.ID,
		OwnerPlayerID: bunker.OwnerPlayerID,
		Captured:      bunker.Captured,
		From:          turret.Pos,
		To:            aimPt,
		TTL:           4,
	})

	self.recordEvent(FrameEvent{
		Type:      "bunker_laser",
		Actor:     bunker.Name,
		Target:    targetName,
		Pos:       toVec3(aimPt),
		Damage:    dmg,
		Direction: bearing,
		Detail:    turret.ID,
	})

	if remaining <= 0 {
		self.recordEvent(FrameEvent{
			Type:   "destroy",
			Actor:  bunker.Name,
			Target: targetName,
			Pos:    toVec3(aimPt),
		})
		target.kill()
	}
}
