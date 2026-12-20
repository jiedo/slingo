package core

import (
	"math"

	"slingo/ui"
)

// HitboxBox defines an oriented bounding box (OBB) in vehicle-local space:
//   - +X: vehicle forward (along chassis heading, or turret aim_direction when FollowAim is true)
//   - +Y: vehicle left (perpendicular to heading in the XY ground plane)
//   - +Z: up (height above ground at the vehicle's position)
//
// Separating movement colliders from multi-box hitboxes lets the same collision engine
// represent both modern tanks (hull + turret) and future medieval catapults (timber base + upright frame)
// purely through profile configuration.
type HitboxBox struct {
	Offset      ui.Vector // local center offset relative to vehicle ground position
	HalfExtents ui.Vector // half-length (X), half-width (Y), half-height (Z)
	FollowAim   bool      // if true, yaw follows aim_direction; otherwise chassis direction
}

// VehicleCollisionProfile unifies movement collision, projectile hitboxes, and launch height.
type VehicleCollisionProfile struct {
	MoveRadius   float64     // 2D circle radius for vehicle-to-vehicle, boundary, and pickup collisions
	MuzzleHeight float64     // projectile release height above vehicle ground position
	Hitboxes     []HitboxBox // 3D OBBs used for continuous projectile hit detection
}

// DefaultVehicleCollisionProfile matches the current 3D tank visual geometry in web/viewer3d.html:
//   - Hull + tracks + skirts: length ~6.6m (-3.14..+3.48), width ~5.2m (±2.6), height 0..1.8m
//   - Turret (tracks aim_direction): length ~3.8m, width ~3.3m, height 1.66..2.8m
func DefaultVehicleCollisionProfile() VehicleCollisionProfile {
	return VehicleCollisionProfile{
		MoveRadius:   CatapultRadius,
		MuzzleHeight: MuzzleHeight,
		Hitboxes: []HitboxBox{
			{
				Offset:      ui.Vector{X: 0.17, Y: 0.0, Z: 0.90},
				HalfExtents: ui.Vector{X: 3.30, Y: 2.60, Z: 0.90},
				FollowAim:   false,
			},
			{
				Offset:      ui.Vector{X: 0.0, Y: 0.0, Z: 2.22},
				HalfExtents: ui.Vector{X: 1.90, Y: 1.65, Z: 0.58},
				FollowAim:   true,
			},
		},
	}
}

// MedievalCatapultCollisionProfile provides a ready-to-use profile preset for a future
// medieval siege catapult/trebuchet (wide wheeled timber base + tall A-frame upright,
// excluding the swinging throwing arm from rigid collision).
func MedievalCatapultCollisionProfile() VehicleCollisionProfile {
	return VehicleCollisionProfile{
		MoveRadius:   3.2,
		MuzzleHeight: 3.4,
		Hitboxes: []HitboxBox{
			{
				// Heavy wheeled timber chassis base
				Offset:      ui.Vector{X: 0.0, Y: 0.0, Z: 0.75},
				HalfExtents: ui.Vector{X: 3.20, Y: 2.30, Z: 0.75},
				FollowAim:   false,
			},
			{
				// Tall upright A-frame / axle supports (narrower than base, taller)
				Offset:      ui.Vector{X: 0.15, Y: 0.0, Z: 2.35},
				HalfExtents: ui.Vector{X: 1.40, Y: 1.35, Z: 1.05},
				FollowAim:   false,
			},
		},
	}
}

func lerpVec3(a, b ui.Vector, t float64) ui.Vector {
	return ui.Vector{
		X: a.X + (b.X-a.X)*t,
		Y: a.Y + (b.Y-a.Y)*t,
		Z: a.Z + (b.Z-a.Z)*t,
	}
}

// pointAABBDistSq returns the squared Euclidean distance from point p to the axis-aligned box
// centered at origin with half-extents h.
func pointAABBDistSq(p, h ui.Vector) float64 {
	var dx, dy, dz float64
	if p.X < -h.X {
		dx = -h.X - p.X
	} else if p.X > h.X {
		dx = p.X - h.X
	}
	if p.Y < -h.Y {
		dy = -h.Y - p.Y
	} else if p.Y > h.Y {
		dy = p.Y - h.Y
	}
	if p.Z < -h.Z {
		dz = -h.Z - p.Z
	} else if p.Z > h.Z {
		dz = p.Z - h.Z
	}
	return dx*dx + dy*dy + dz*dz
}

// segmentAABBIntersect tests segment a -> b (t in [0, 1]) against the origin-centered AABB [-h, +h]
// using the slab method. Returns (true, tEnter, tExit) when intersecting.
func segmentAABBIntersect(a, b, h ui.Vector) (bool, float64, float64) {
	tMin := 0.0
	tMax := 1.0

	checkAxis := func(a0, b0, ext float64) bool {
		d := b0 - a0
		if math.Abs(d) < 1e-12 {
			return a0 >= -ext && a0 <= ext
		}
		invD := 1.0 / d
		t1 := (-ext - a0) * invD
		t2 := (ext - a0) * invD
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tMin {
			tMin = t1
		}
		if t2 < tMax {
			tMax = t2
		}
		return tMin <= tMax
	}

	if !checkAxis(a.X, b.X, h.X) || !checkAxis(a.Y, b.Y, h.Y) || !checkAxis(a.Z, b.Z, h.Z) {
		return false, 0, 0
	}
	return true, tMin, tMax
}

// sweptSphereBoxTOI computes the earliest time of impact t in [0, 1] for a sphere of given radius
// moving along vehicle-relative segment relStart -> relEnd against a single HitboxBox oriented by yawDeg.
func sweptSphereBoxTOI(relStart, relEnd ui.Vector, radius float64, box HitboxBox, yawDeg float64) (bool, float64) {
	yawRad := yawDeg * math.Pi / 180.0
	cosY := math.Cos(yawRad)
	sinY := math.Sin(yawRad)

	// Rotate into box-local coordinates (rotate by -yaw around Z, then subtract Offset)
	toLocal := func(v ui.Vector) ui.Vector {
		return ui.Vector{
			X: (v.X*cosY + v.Y*sinY) - box.Offset.X,
			Y: (-v.X*sinY + v.Y*cosY) - box.Offset.Y,
			Z: v.Z - box.Offset.Z,
		}
	}

	a := toLocal(relStart)
	b := toLocal(relEnd)
	rSq := radius * radius

	// Already overlapping at start of tick
	if pointAABBDistSq(a, box.HalfExtents) <= rSq {
		return true, 0.0
	}

	// Broad-phase exact slab test against expanded AABB (Minkowski outer bound)
	expanded := ui.Vector{
		X: box.HalfExtents.X + radius,
		Y: box.HalfExtents.Y + radius,
		Z: box.HalfExtents.Z + radius,
	}
	hit, tEnter, tExit := segmentAABBIntersect(a, b, expanded)
	if !hit {
		return false, 0
	}

	// Fast-path: face hits touch the exact rounded box right at tEnter
	if pointAABBDistSq(lerpVec3(a, b, tEnter), box.HalfExtents) <= rSq {
		return true, tEnter
	}

	// Edge/corner region: distSq(lerp(a, b, t), AABB) is convex in t on [tEnter, tExit].
	// Use ternary search to locate the minimum distance along the segment.
	lo, hi := tEnter, tExit
	for i := 0; i < 16; i++ {
		m1 := lo + (hi-lo)/3.0
		m2 := hi - (hi-lo)/3.0
		d1 := pointAABBDistSq(lerpVec3(a, b, m1), box.HalfExtents)
		d2 := pointAABBDistSq(lerpVec3(a, b, m2), box.HalfExtents)
		if d1 < d2 {
			hi = m2
		} else {
			lo = m1
		}
	}
	tBest := 0.5 * (lo + hi)
	if pointAABBDistSq(lerpVec3(a, b, tBest), box.HalfExtents) > rSq {
		return false, 0
	}

	// Binary search [tEnter, tBest] for the earliest contact time
	blo, bhi := tEnter, tBest
	for i := 0; i < 12; i++ {
		mid := 0.5 * (blo + bhi)
		if pointAABBDistSq(lerpVec3(a, b, mid), box.HalfExtents) <= rSq {
			bhi = mid
		} else {
			blo = mid
		}
	}
	return true, bhi
}

// sweptSphereHitVehicle tests a moving projectile (ballP0 -> ballP1, ballRadius) against a moving
// vehicle (cataP0 -> cataP1) across all HitboxBoxes in its VehicleCollisionProfile.
// Returns whether a hit occurred, the earliest TOI in [0, 1], and the world-space impact position.
func sweptSphereHitVehicle(
	ballP0, ballP1 ui.Vector,
	ballRadius float64,
	cataP0, cataP1 ui.Vector,
	dirDeg, aimDeg float64,
	profile VehicleCollisionProfile,
) (bool, float64, ui.Vector) {
	relStart := ui.Vector{
		X: ballP0.X - cataP0.X,
		Y: ballP0.Y - cataP0.Y,
		Z: ballP0.Z - cataP0.Z,
	}
	relEnd := ui.Vector{
		X: ballP1.X - cataP1.X,
		Y: ballP1.Y - cataP1.Y,
		Z: ballP1.Z - cataP1.Z,
	}

	// Fallback to legacy sphere check if a custom profile has no hitboxes defined
	if len(profile.Hitboxes) == 0 {
		centerOffset := ui.Vector{X: 0, Y: 0, Z: profile.MuzzleHeight * 0.5}
		c0 := ui.Vector{X: cataP0.X + centerOffset.X, Y: cataP0.Y + centerOffset.Y, Z: cataP0.Z + centerOffset.Z}
		c1 := ui.Vector{X: cataP1.X + centerOffset.X, Y: cataP1.Y + centerOffset.Y, Z: cataP1.Z + centerOffset.Z}
		if hit, toi := sweptSpheresTOI(ballP0, ballP1, ballRadius, c0, c1, profile.MoveRadius); hit {
			return true, toi, lerpVec3(ballP0, ballP1, toi)
		}
		return false, 0, ui.Vector{}
	}

	bestHit := false
	bestTOI := 2.0
	for _, box := range profile.Hitboxes {
		yaw := dirDeg
		if box.FollowAim {
			yaw = aimDeg
		}
		if hit, toi := sweptSphereBoxTOI(relStart, relEnd, ballRadius, box, yaw); hit {
			if !bestHit || toi < bestTOI {
				bestHit = true
				bestTOI = toi
			}
		}
	}
	if !bestHit {
		return false, 0, ui.Vector{}
	}
	return true, bestTOI, lerpVec3(ballP0, ballP1, bestTOI)
}

// sweptSpheresTOI computes the earliest time of impact t in [0, 1] between two linearly moving
// spheres (a0 -> a1 with radius rA, and b0 -> b1 with radius rB).
func sweptSpheresTOI(a0, a1 ui.Vector, rA float64, b0, b1 ui.Vector, rB float64) (bool, float64) {
	d0x := a0.X - b0.X
	d0y := a0.Y - b0.Y
	d0z := a0.Z - b0.Z

	rSum := rA + rB
	rSumSq := rSum * rSum
	c := d0x*d0x + d0y*d0y + d0z*d0z - rSumSq
	if c <= 0 {
		return true, 0.0
	}

	vx := (a1.X - a0.X) - (b1.X - b0.X)
	vy := (a1.Y - a0.Y) - (b1.Y - b0.Y)
	vz := (a1.Z - a0.Z) - (b1.Z - b0.Z)

	a := vx*vx + vy*vy + vz*vz
	if a < 1e-12 {
		return false, 0
	}

	b := 2.0 * (d0x*vx + d0y*vy + d0z*vz)
	if b >= 0 {
		// Moving apart from the start
		return false, 0
	}

	disc := b*b - 4.0*a*c
	if disc < 0 {
		return false, 0
	}

	t := (-b - math.Sqrt(disc)) / (2.0 * a)
	if t >= 0.0 && t <= 1.0 {
		return true, t
	}
	return false, 0
}

// findGroundImpactT finds the earliest t in [0, 1] where segment p0 -> p1 hits or drops below
// the terrain surface, using adaptive stepping + binary search refinement to prevent tunneling
// through steep hill crests.
func (self *Ground) findGroundImpactT(p0, p1 ui.Vector) (bool, float64, ui.Vector) {
	if z0 := self.HeightAt(p0.X, p0.Y); p0.Z <= z0 {
		return true, 0.0, ui.Vector{X: p0.X, Y: p0.Y, Z: z0}
	}

	dist := dist3D(p0, p1)
	steps := int(math.Ceil(dist / 1.0)) // sample at least every ~1m along trajectory
	if steps < 1 {
		steps = 1
	}
	if steps > 32 {
		steps = 32
	}

	prevT := 0.0
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		p := lerpVec3(p0, p1, t)
		if p.Z <= self.HeightAt(p.X, p.Y) {
			// Refine impact point on [prevT, t] via binary search
			lo, hi := prevT, t
			for k := 0; k < 10; k++ {
				mid := 0.5 * (lo + hi)
				pm := lerpVec3(p0, p1, mid)
				if pm.Z <= self.HeightAt(pm.X, pm.Y) {
					hi = mid
				} else {
					lo = mid
				}
			}
			impact := lerpVec3(p0, p1, hi)
			impact.Z = self.HeightAt(impact.X, impact.Y)
			return true, hi, impact
		}
		prevT = t
	}

	return false, 1.0, p1
}
