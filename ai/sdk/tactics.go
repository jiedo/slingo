package sdk

import (
	"math"

	"slingo/ui"
)

const (
	gravityConst        = 9.8
	muzzleHeight        = 1.0
	airDragApprox       = 0.02
	maxFireSpeed        = 75.0
	minFireSpeed        = 5.0
	arenaHalfSizeApprox = 160.0
	arenaSafeMargin     = 138.0
)

func NormalizeAngle(deg float64) float64 {
	deg = math.Mod(deg, 360.0)
	if deg < 0 {
		deg += 360.0
	}
	if deg >= 360.0 {
		deg = 0
	}
	return deg
}

// SignedAngleDiff returns the shortest signed angular difference (target - cur) in (-180, 180].
// Positive means turn counter-clockwise (right wheel force > left wheel force).
func SignedAngleDiff(cur, target float64) float64 {
	d := math.Mod(target-cur+540.0, 360.0) - 180.0
	return d
}

func Bearing(from, to ui.Vector) float64 {
	return NormalizeAngle(math.Atan2(to.Y-from.Y, to.X-from.X) * 180.0 / math.Pi)
}

func Dist2D(a, b ui.Vector) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

func clampForce(v, limit float64) float64 {
	if v > limit {
		return limit
	}
	if v < -limit {
		return -limit
	}
	return v
}

func SlingVelocity(s *ui.Sling) ui.Vector {
	return ui.Vector{
		X: (s.Left_wheel_speed.X + s.Right_wheel_speed.X) / 2.0,
		Y: (s.Left_wheel_speed.Y + s.Right_wheel_speed.Y) / 2.0,
		Z: (s.Left_wheel_speed.Z + s.Right_wheel_speed.Z) / 2.0,
	}
}

func ClosestEnemy(pos ui.Vector, enemies []*ui.Sling) (*ui.Sling, float64) {
	if len(enemies) == 0 {
		return nil, 0
	}
	best := enemies[0]
	bestDist := Dist2D(pos, best.Pos)
	for _, e := range enemies[1:] {
		d := Dist2D(pos, e.Pos)
		if d < bestDist {
			best = e
			bestDist = d
		}
	}
	return best, bestDist
}

// PickOpportunisticTarget selects an enemy favoring weakened targets and safe engagement ranges
// rather than blindly dueling the healthiest nearest opponent.
func PickOpportunisticTarget(pos ui.Vector, enemies []*ui.Sling, minSafeDist, maxPrefDist float64) (*ui.Sling, float64) {
	if len(enemies) == 0 {
		return nil, 0
	}
	var best *ui.Sling
	bestScore := math.Inf(1)
	bestDist := 0.0

	for _, e := range enemies {
		if e == nil {
			continue
		}
		d := Dist2D(pos, e.Pos)
		// Lower score is better: prioritize low-life enemies and comfortable ranges
		score := d + float64(e.Life)*0.65
		if d < minSafeDist {
			score += (minSafeDist - d) * 0.8
		}
		if d > maxPrefDist {
			score += (d - maxPrefDist) * 1.4
		}
		if score < bestScore {
			bestScore = score
			best = e
			bestDist = d
		}
	}
	return best, bestDist
}

// PickBunkerTarget selects the highest-priority bunker target (gate to breach first,
// then core when close/inside, then nearby defense turrets).
func PickBunkerTarget(pos ui.Vector, targets []*ui.BunkerTarget) (*ui.BunkerTarget, float64) {
	if len(targets) == 0 {
		return nil, 0
	}
	var best *ui.BunkerTarget
	bestScore := math.Inf(1)
	bestDist := 0.0
	for _, t := range targets {
		if t == nil || t.HP <= 0 {
			continue
		}
		d := Dist2D(pos, t.Pos)
		score := d
		switch t.Kind {
		case "core":
			// Strongly prioritize core when already inside/close to the bunker
			if d < 42.0 {
				score -= 45.0
			} else {
				score += 30.0
			}
		case "gate":
			score -= 20.0
		case "turret":
			score -= 8.0
		}
		if score < bestScore {
			bestScore = score
			best = t
			bestDist = d
		}
	}
	return best, bestDist
}

// PatrolPoint returns a wide outer-ring patrol waypoint (radius ~115m) so bots never
// drive blindly into the arena center (0, 0) where a central bunker fortress sits.
func PatrolPoint(pos ui.Vector, step int) ui.Vector {
	baseAng := math.Atan2(pos.Y, pos.X)
	if math.Hypot(pos.X, pos.Y) < 25.0 {
		baseAng = float64(step) * 0.4
	}
	ang := baseAng + 0.55
	return ui.Vector{
		X: 115.0 * math.Cos(ang),
		Y: 115.0 * math.Sin(ang),
	}
}

// WallUnstuck detects when a bot is pinned against a bunker wall or obstacle and outputs
// a brief lateral/reverse escape maneuver so it skirts smoothly around the barrier.
type WallUnstuck struct {
	hasLast      bool
	lastPos      ui.Vector
	stuckCount   int
	escapeSteps  int
	escapeSign   float64
	escapeTarget ui.Vector
}

// Check inspects movement progress and returns an escape wheel-force command when stuck.
func (w *WallUnstuck) Check(pos ui.Vector, dir float64, maxForce float64) (float64, float64, bool) {
	if w.escapeSteps > 0 {
		w.escapeSteps--
		w.lastPos = pos
		lf, rf := SteerTowards(pos, dir, w.escapeTarget, maxForce)
		return lf, rf, true
	}
	if !w.hasLast {
		w.hasLast = true
		w.lastPos = pos
		w.escapeSign = 1.0
		return 0, 0, false
	}
	moved := Dist2D(pos, w.lastPos)
	w.lastPos = pos
	if moved < 1.4 {
		w.stuckCount++
	} else {
		w.stuckCount = 0
		return 0, 0, false
	}
	if w.stuckCount >= 3 {
		w.stuckCount = 0
		w.escapeSign = -w.escapeSign
		// Sidestep 105 degrees off current heading (combines backing off + skirting around the wall)
		escAng := NormalizeAngle(dir + 105.0*w.escapeSign)
		rad := escAng * math.Pi / 180.0
		w.escapeTarget = ui.Vector{
			X: pos.X + 36.0*math.Cos(rad),
			Y: pos.Y + 36.0*math.Sin(rad),
		}
		if math.Abs(w.escapeTarget.X) > arenaSafeMargin {
			w.escapeTarget.X = math.Copysign(arenaSafeMargin, w.escapeTarget.X)
		}
		if math.Abs(w.escapeTarget.Y) > arenaSafeMargin {
			w.escapeTarget.Y = math.Copysign(arenaSafeMargin, w.escapeTarget.Y)
		}
		w.escapeSteps = 2
		lf, rf := SteerTowards(pos, dir, w.escapeTarget, maxForce)
		return lf, rf, true
	}
	return 0, 0, false
}

// EngageBunkerTarget maneuvers toward and fires upon a hostile bunker target (gate, turret, or core).
// Returns true if a bunker target was engaged.
func EngageBunkerTarget(b *BaseBot, pos ui.Vector, dir float64, energy int, bunkerTargets []*ui.BunkerTarget, maxForce float64) bool {
	bt, btDist := PickBunkerTarget(pos, bunkerTargets)
	if bt == nil {
		return false
	}
	standoff := 34.0
	if bt.Kind == "core" {
		standoff = 22.0
	}
	if btDist > standoff {
		lf, rf := SteerTowards(pos, dir, bt.Pos, maxForce)
		b.Run(lf, rf)
	} else if btDist < standoff*0.55 {
		// Keep a bit of clearance so shots don't clip right at the muzzle
		awayAng := NormalizeAngle(Bearing(bt.Pos, pos))
		rad := awayAng * math.Pi / 180.0
		backPt := ui.Vector{X: pos.X + 18.0*math.Cos(rad), Y: pos.Y + 18.0*math.Sin(rad)}
		lf, rf := SteerTowards(pos, dir, backPt, maxForce*0.85)
		b.Run(lf, rf)
	} else {
		b.Run(0, 0)
	}

	if b.IsLoaded() && energy >= 32 {
		prefElev := 24.0
		if bt.Kind == "core" && btDist < 40.0 {
			prefElev = 13.0 // flat direct shot underneath the overhead armored canopy
		}
		bearing, elev, speed, _, ok := SolveBallistic3D(pos, bt.Pos, prefElev)
		if ok && b.Aim(bearing, elev) {
			b.Fire(speed)
		}
	}
	return true
}

// SolveBallistic3D computes bearing, adjusted elevation, launch speed, and flight time
// accounting for 3D elevation delta (target.Z - muzzle.Z) and first-order air drag.
func SolveBallistic3D(shooter, target ui.Vector, preferredElev float64) (bearing, elev, speed, flightTime float64, ok bool) {
	r := Dist2D(shooter, target)
	if r < 1.0 {
		return 0, preferredElev, minFireSpeed, 0.2, false
	}
	bearing = Bearing(shooter, target)
	dz := target.Z - (shooter.Z + muzzleHeight)

	elev = preferredElev
	minElev := math.Atan2(dz, r)*180.0/math.Pi + 10.0
	if elev < minElev {
		elev = minElev
	}
	if elev < 10.0 {
		elev = 10.0
	}
	if elev > 80.0 {
		elev = 80.0
	}

	rad := elev * math.Pi / 180.0
	cosE := math.Cos(rad)
	tanE := math.Tan(rad)
	denom := r*tanE - dz
	if denom <= 0.1 {
		return bearing, elev, maxFireSpeed, 0, false
	}

	v0 := math.Sqrt((gravityConst * r * r) / (2.0 * cosE * cosE * denom))
	t := r / (v0 * cosE)
	// First-order compensation for aerodynamic drag
	v := v0 * (1.0 + 0.45*airDragApprox*t)
	if v > maxFireSpeed {
		v = maxFireSpeed
	}
	if v < minFireSpeed {
		v = minFireSpeed
	}
	return bearing, elev, v, t, true
}

// SolveLeadShot iteratively predicts where a moving target will be when the projectile arrives,
// preferring flatter high-velocity trajectories when within launch speed limits so fast targets
// have less time to drift out of the impact zone.
func SolveLeadShot(shooter, targetPos, targetVel ui.Vector, preferredElev float64) (bearing, elev, speed, flightTime float64, ok bool) {
	// Prefer a brisker flat arc if the caller passed a high lob angle (>30 deg)
	tryElev := preferredElev
	if tryElev > 30.0 {
		tryElev = 26.0
	}
	pred := targetPos
	for iter := 0; iter < 3; iter++ {
		bearing, elev, speed, flightTime, ok = SolveBallistic3D(shooter, pred, tryElev)
		if !ok || speed >= maxFireSpeed*0.92 {
			// Fall back to caller's preferred higher elevation for long range / steep hills
			tryElev = preferredElev
			bearing, elev, speed, flightTime, ok = SolveBallistic3D(shooter, pred, tryElev)
			if !ok {
				return
			}
		}
		// Damped lead (0.9) tracks fast moving targets without wildly overshooting
		leadT := flightTime * 0.90
		pred = ui.Vector{
			X: targetPos.X + targetVel.X*leadT,
			Y: targetPos.Y + targetVel.Y*leadT,
			Z: targetPos.Z,
		}
	}
	return SolveBallistic3D(shooter, pred, tryElev)
}

// PredictImpact extrapolates an in-flight projectile's ground landing point and time-to-impact,
// incorporating first-order aerodynamic drag on horizontal travel.
func PredictImpact(ball *ui.Pill, groundZ float64) (impact ui.Vector, tImpact float64, ok bool) {
	if ball == nil || ball.Is_carried {
		return ui.Vector{}, 0, false
	}
	speedSq := ball.Speed.X*ball.Speed.X + ball.Speed.Y*ball.Speed.Y + ball.Speed.Z*ball.Speed.Z
	if speedSq < 2.0 {
		return ui.Vector{}, 0, false
	}
	dz := ball.Pos.Z - groundZ
	if dz < 0 {
		dz = 0
	}
	disc := ball.Speed.Z*ball.Speed.Z + 2.0*gravityConst*dz
	if disc < 0 {
		return ui.Vector{}, 0, false
	}
	t := (ball.Speed.Z + math.Sqrt(disc)) / gravityConst
	if t <= 0.05 {
		return ui.Vector{}, 0, false
	}
	// Exponential drag integral: integral_0^t exp(-k*s) ds = (1 - exp(-k*t)) / k
	horizTime := t
	if airDragApprox*t > 1e-4 {
		horizTime = (1.0 - math.Exp(-airDragApprox*t)) / airDragApprox
	}
	return ui.Vector{
		X: ball.Pos.X + ball.Speed.X*horizTime,
		Y: ball.Pos.Y + ball.Speed.Y*horizTime,
		Z: groundZ,
	}, t, true
}

// FindIncomingThreat returns the most urgent incoming projectile expected to land near myPos.
func FindIncomingThreat(myPos ui.Vector, pills []*ui.Pill, dangerRadius, maxTime float64) (*ui.Pill, ui.Vector, float64) {
	var worst *ui.Pill
	var worstImpact ui.Vector
	bestTime := maxTime + 1.0

	for _, p := range pills {
		if p == nil || p.Is_carried {
			continue
		}
		// Must be moving toward us (dot(ballPos - myPos, ballSpeed) < 0)
		rx := p.Pos.X - myPos.X
		ry := p.Pos.Y - myPos.Y
		if rx*p.Speed.X+ry*p.Speed.Y >= 0 {
			continue
		}
		impact, t, ok := PredictImpact(p, myPos.Z)
		if !ok || t > maxTime {
			continue
		}
		if Dist2D(myPos, impact) <= dangerRadius && t < bestTime {
			worst = p
			worstImpact = impact
			bestTime = t
		}
	}
	return worst, worstImpact, bestTime
}

// ComputeEvadePoint selects the highest-scoring evasion waypoint perpendicular/away from
// an incoming shell's impact point, avoiding arena walls and nearby enemies while favoring
// directions aligned with the chassis (forward or reverse) for instant acceleration.
func ComputeEvadePoint(pos ui.Vector, curDir float64, threat *ui.Pill, impact ui.Vector, enemies []*ui.Sling) ui.Vector {
	incAngle := math.Atan2(threat.Speed.Y, threat.Speed.X)
	awayImpact := math.Atan2(pos.Y-impact.Y, pos.X-impact.X)

	candidates := []float64{
		incAngle + math.Pi/2.0,
		incAngle - math.Pi/2.0,
		incAngle + math.Pi*0.35,
		incAngle - math.Pi*0.35,
		incAngle + math.Pi*0.65,
		incAngle - math.Pi*0.65,
		awayImpact,
	}

	const stepDist = 30.0
	bestPt := ui.Vector{X: pos.X + stepDist*math.Cos(candidates[0]), Y: pos.Y + stepDist*math.Sin(candidates[0])}
	bestScore := math.Inf(-1)

	for _, ang := range candidates {
		cand := ui.Vector{
			X: pos.X + stepDist*math.Cos(ang),
			Y: pos.Y + stepDist*math.Sin(ang),
		}
		// 1. Distance away from predicted impact point
		score := Dist2D(cand, impact) * 1.4

		// 2. Strongly avoid driving into arena walls
		if math.Abs(cand.X) > arenaSafeMargin {
			score -= (math.Abs(cand.X) - arenaSafeMargin) * 3.0
		}
		if math.Abs(cand.Y) > arenaSafeMargin {
			score -= (math.Abs(cand.Y) - arenaSafeMargin) * 3.0
		}

		// 3. Avoid dodging directly toward close enemies
		for _, e := range enemies {
			if e == nil {
				continue
			}
			d := Dist2D(cand, e.Pos)
			if d < 45.0 {
				score -= (45.0 - d) * 0.7
			}
		}

		// 4. Favor alignment with current forward OR reverse heading (no pivot delay!)
		candDeg := NormalizeAngle(ang * 180.0 / math.Pi)
		diff := math.Abs(SignedAngleDiff(curDir, candDeg))
		align := math.Abs(math.Cos(diff * math.Pi / 180.0)) // 1.0 when straight ahead or straight behind
		score += align * 14.0

		if score > bestScore {
			bestScore = score
			bestPt = cand
		}
	}
	return bestPt
}

// IsUnderCrossfire returns true when multiple enemies are pressuring pos simultaneously.
func IsUnderCrossfire(pos ui.Vector, enemies []*ui.Sling, radius float64) bool {
	nearCount := 0
	veryClose := 0
	for _, e := range enemies {
		if e == nil {
			continue
		}
		d := Dist2D(pos, e.Pos)
		if d <= radius {
			nearCount++
		}
		if d <= radius*0.55 {
			veryClose++
		}
	}
	return nearCount >= 2 || (veryClose >= 1 && len(enemies) >= 2)
}

// ComputeSafeRetreatPoint computes a survival-oriented retreat waypoint away from enemy clusters
// and arena corners, gently biased toward safe energy packs when available.
func ComputeSafeRetreatPoint(pos ui.Vector, enemies []*ui.Sling, packs []*ui.EnergyPack) ui.Vector {
	rx, ry := 0.0, 0.0
	for _, e := range enemies {
		if e == nil {
			continue
		}
		dx := pos.X - e.Pos.X
		dy := pos.Y - e.Pos.Y
		d := math.Hypot(dx, dy)
		if d < 1e-3 {
			d = 1e-3
		}
		w := 1.0 / ((d + 12.0) * (d + 12.0))
		rx += (dx / d) * w
		ry += (dy / d) * w
	}

	// Soft inward boundary push so retreating bots don't pin themselves against walls/corners
	if math.Abs(pos.X) > 105.0 {
		rx -= math.Copysign((math.Abs(pos.X)-105.0)*0.00018, pos.X)
	}
	if math.Abs(pos.Y) > 105.0 {
		ry -= math.Copysign((math.Abs(pos.Y)-105.0)*0.00018, pos.Y)
	}

	mag := math.Hypot(rx, ry)
	if mag < 1e-6 {
		// Default toward a safe mid-ring point away from origin
		return ui.Vector{X: -pos.X * 0.25, Y: -pos.Y * 0.25}
	}
	rx /= mag
	ry /= mag

	// If a safe energy pack lies roughly in the retreat hemisphere, steer toward it
	var bestPack *ui.EnergyPack
	bestPackDist := 90.0
	for _, p := range packs {
		if p == nil {
			continue
		}
		d := Dist2D(pos, p.Pos)
		if d >= bestPackDist {
			continue
		}
		px := (p.Pos.X - pos.X) / math.Max(d, 1.0)
		py := (p.Pos.Y - pos.Y) / math.Max(d, 1.0)
		if px*rx+py*ry < -0.15 {
			continue
		}
		// Ensure pack is not right next to an enemy
		safe := true
		for _, e := range enemies {
			if e != nil && Dist2D(p.Pos, e.Pos) < 28.0 {
				safe = false
				break
			}
		}
		if safe {
			bestPackDist = d
			bestPack = p
		}
	}
	if bestPack != nil {
		return bestPack.Pos
	}

	targetX := pos.X + rx*45.0
	targetY := pos.Y + ry*45.0
	if targetX > arenaSafeMargin {
		targetX = arenaSafeMargin
	} else if targetX < -arenaSafeMargin {
		targetX = -arenaSafeMargin
	}
	if targetY > arenaSafeMargin {
		targetY = arenaSafeMargin
	} else if targetY < -arenaSafeMargin {
		targetY = -arenaSafeMargin
	}
	return ui.Vector{X: targetX, Y: targetY}
}

// SteerTowards computes differential wheel forces to drive from curPos/curDir toward targetPos.
// Uses reverse-gear steering when targetPos is behind the vehicle (|diff| > 115 deg) for instant
// evasion and kiting without slow 180-degree pivots.
func SteerTowards(curPos ui.Vector, curDir float64, targetPos ui.Vector, maxForce float64) (leftForce, rightForce float64) {
	desired := Bearing(curPos, targetPos)
	diff := SignedAngleDiff(curDir, desired)
	absDiff := math.Abs(diff)

	// Target is mostly behind us: drive in reverse at full authority instead of pivoting 180°
	if absDiff > 115.0 {
		rearDir := NormalizeAngle(curDir + 180.0)
		rearDiff := SignedAngleDiff(rearDir, desired) // in [-65, 65]
		turnRatio := rearDiff / 65.0
		base := -maxForce * (1.0 - 0.25*math.Abs(turnRatio))
		delta := maxForce * 0.60 * turnRatio
		return clampForce(base-delta, maxForce), clampForce(base+delta, maxForce)
	}

	// Side-band: fast pivot in place toward target
	if absDiff > 75.0 {
		if diff > 0 {
			return -maxForce, maxForce
		}
		return maxForce, -maxForce
	}

	// Forward arc: high-speed differential steering
	turnRatio := diff / 75.0 // [-1, 1]
	base := maxForce * (1.0 - 0.25*math.Abs(turnRatio))
	delta := maxForce * 0.65 * turnRatio
	return clampForce(base-delta, maxForce), clampForce(base+delta, maxForce)
}

// EnsureLoaded attempts to reload preferred material first, falling back to the alternate material.
func EnsureLoaded(b *BaseBot, prefer ui.Material) bool {
	if b.IsLoaded() {
		return true
	}
	nPb, nSt := b.GetCartridge()
	if prefer == ui.Plumbum {
		if nPb > 0 {
			return b.Reload(ui.Plumbum)
		}
		if nSt > 0 {
			return b.Reload(ui.Stone)
		}
	} else {
		if nSt > 0 {
			return b.Reload(ui.Stone)
		}
		if nPb > 0 {
			return b.Reload(ui.Plumbum)
		}
	}
	return false
}

// ForageGroundAmmo steers toward and picks up the closest intact ground round when out of ammo.
func ForageGroundAmmo(b *BaseBot, pos ui.Vector, dir float64, pills []*ui.Pill, maxForce float64) bool {
	var best *ui.Pill
	bestScore := math.Inf(1)
	bestDist := 0.0

	for _, p := range pills {
		if p == nil || p.Is_carried {
			continue
		}
		sp := math.Sqrt(p.Speed.X*p.Speed.X + p.Speed.Y*p.Speed.Y + p.Speed.Z*p.Speed.Z)
		if sp > 0.5 {
			continue
		}
		d := Dist2D(pos, p.Pos)
		score := d
		if p.Material == ui.Plumbum {
			score *= 0.72
		}
		if score < bestScore {
			bestScore = score
			bestDist = d
			best = p
		}
	}
	if best == nil {
		return false
	}
	energy, _ := b.GetState()
	if bestDist <= 4.8 {
		b.Run(0, 0)
		if energy < 8 {
			return true
		}
		b.PickUp(best.Material, 3)
	} else {
		if energy < 12 {
			b.Run(0, 0)
			return true
		}
		cruise := maxForce
		if cruise > 185.0 {
			cruise = 185.0
		}
		if bestDist < 12.0 && cruise > 65.0 {
			cruise = 65.0
		}
		lf, rf := SteerTowards(pos, dir, best.Pos, cruise)
		b.Run(lf, rf)
	}
	return true
}

// SeekEnergyPack steers efficiently toward the closest visible energy pack without wasting energy
// on redundant scans/run tweaks, while keeping nav bursts short enough to stay responsive to threats.
func SeekEnergyPack(b *BaseBot, pos ui.Vector, dir float64, packs []*ui.EnergyPack, maxForce float64) bool {
	if len(packs) == 0 {
		return false
	}
	best := packs[0]
	bestDist := Dist2D(pos, best.Pos)
	for _, p := range packs[1:] {
		if p == nil {
			continue
		}
		d := Dist2D(pos, p.Pos)
		if d < bestDist {
			best = p
			bestDist = d
		}
	}
	if best == nil {
		return false
	}
	cruise := maxForce
	if cruise < 165.0 {
		cruise = 165.0
	}
	if cruise > 195.0 {
		cruise = 195.0
	}

	curPos := pos
	curDir := dir
	curLF, curRF := b.GetWheelForce()

	// Drive toward the locked energy pack for up to 6 zero-energy nav steps before re-scanning
	for step := 0; step < 6 && !b.IsStopped(); step++ {
		if Dist2D(curPos, best.Pos) <= 3.5 {
			break
		}
		lf, rf := SteerTowards(curPos, curDir, best.Pos, cruise)
		if math.Abs(lf-curLF)+math.Abs(rf-curRF) > 25.0 || (curLF == 0 && curRF == 0) {
			if b.Run(lf, rf) {
				curLF, curRF = lf, rf
			}
		}
		energy, life := b.GetState()
		if life <= 0 || energy <= 0 {
			break
		}
		curPos = b.GetPosition()
		curDir = b.GetDirection()
	}
	return true
}
