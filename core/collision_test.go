package core

import (
	"math"
	"testing"

	"slingo/ui"
)

func newTestFlatGround() *Ground {
	g := NewGround()
	g.SetSeed(42)
	g.ConfigureEnvironment("flat", false)
	return g
}

func TestCollision_HighSpeedProjectileNoTunneling(t *testing.T) {
	g := newTestFlatGround()
	target := g.New_catapult_at(0, 2)
	target.Bot = &noopBot{name: "target"}
	target.name = "target"
	target.mu.Lock()
	target.pos = ui.Vector{X: 0, Y: 0, Z: 0}
	target.prevPos = target.pos
	target.direction = 0
	target.aim_direction = 0
	target.mu.Unlock()

	// Fire a 75 m/s ball that starts in front of the tank (-4.5) and ends behind it (+3.0)
	// in a single tick — previously tunneled straight through the r=2.0 sphere.
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: -4.5, Y: 0, Z: 1.0}, false)
	ball.in_flight = true
	ball.speed = ui.Vector{X: MaxFireSpeed, Y: 0, Z: 0}
	g.balls = append(g.balls, ball)

	lifeBefore := target.life
	g.Update_ground()

	if ball.in_flight {
		t.Fatalf("expected high-speed projectile to hit target via CCD, but it tunneled through (pos=%+v)", ball.pos)
	}
	if target.life >= lifeBefore {
		t.Fatalf("expected target life to decrease from %d, got %d", lifeBefore, target.life)
	}
}

func TestCollision_TankHullAndTurretOBBAlignment(t *testing.T) {
	profile := DefaultVehicleCollisionProfile()
	cataPos := ui.Vector{X: 0, Y: 0, Z: 0}

	// 1. Front nose glacis hit (previously missed by r=2.0 sphere)
	hit, _, _ := sweptSphereHitVehicle(
		ui.Vector{X: 3.1, Y: -5.0, Z: 1.0},
		ui.Vector{X: 3.1, Y: 5.0, Z: 1.0},
		StoneRadius,
		cataPos, cataPos,
		0, 0,
		profile,
	)
	if !hit {
		t.Fatalf("expected shot across front glacis (X=3.1, Z=1.0) to hit hull OBB")
	}

	// 2. Turret upper hit (previously missed by sphere centered at Z=0.5, r=2.0)
	hit, _, _ = sweptSphereHitVehicle(
		ui.Vector{X: -5.0, Y: 0.0, Z: 2.65},
		ui.Vector{X: 5.0, Y: 0.0, Z: 2.65},
		StoneRadius,
		cataPos, cataPos,
		0, 0,
		profile,
	)
	if !hit {
		t.Fatalf("expected shot across turret top (Z=2.65) to hit turret OBB")
	}

	// 3. Shot clearly above turret misses
	hit, _, _ = sweptSphereHitVehicle(
		ui.Vector{X: -5.0, Y: 0.0, Z: 4.0},
		ui.Vector{X: 5.0, Y: 0.0, Z: 4.0},
		StoneRadius,
		cataPos, cataPos,
		0, 0,
		profile,
	)
	if hit {
		t.Fatalf("expected shot at Z=4.0 to pass cleanly over tank")
	}

	// 4. Rotated chassis (direction=90°): hull length is now along Y, width along X.
	// A shot at X=3.4 (parallel to Y) should miss the 2.6m half-width + 0.5m radius = 3.1m.
	hit, _, _ = sweptSphereHitVehicle(
		ui.Vector{X: 3.4, Y: -6.0, Z: 0.9},
		ui.Vector{X: 3.4, Y: 6.0, Z: 0.9},
		StoneRadius,
		cataPos, cataPos,
		90, 90,
		profile,
	)
	if hit {
		t.Fatalf("expected shot at X=3.4 to miss hull rotated 90 degrees (half-width 2.6 + r 0.5 = 3.1)")
	}
}

func TestCollision_MedievalCatapultProfile(t *testing.T) {
	profile := MedievalCatapultCollisionProfile()
	cataPos := ui.Vector{X: 0, Y: 0, Z: 0}

	// Tall upright frame catches high center shot at Z=3.2
	hit, _, _ := sweptSphereHitVehicle(
		ui.Vector{X: -5.0, Y: 0.0, Z: 3.2},
		ui.Vector{X: 5.0, Y: 0.0, Z: 3.2},
		StoneRadius,
		cataPos, cataPos,
		0, 0,
		profile,
	)
	if !hit {
		t.Fatalf("expected high center shot at Z=3.2 to hit medieval catapult upright frame")
	}

	// Upper frame is narrower (half-width 1.35) than base (2.30), so wide high shot at Y=2.2, Z=3.2 misses
	hit, _, _ = sweptSphereHitVehicle(
		ui.Vector{X: -5.0, Y: 2.2, Z: 3.2},
		ui.Vector{X: 5.0, Y: 2.2, Z: 3.2},
		StoneRadius,
		cataPos, cataPos,
		0, 0,
		profile,
	)
	if hit {
		t.Fatalf("expected wide high shot (Y=2.2, Z=3.2) to miss narrower medieval catapult upper frame")
	}
}

func TestCollision_MidAirContinuousInterception(t *testing.T) {
	g := newTestFlatGround()

	// Two stone balls flying head-on at 60 m/s each: in 0.1s they travel 6m each,
	// crossing paths mid-tick at X=0 without being close at either tick start or tick end.
	a := g.NewBall(ui.Stone, ui.Vector{X: -3.0, Y: 0, Z: 15.0}, false)
	a.in_flight = true
	a.speed = ui.Vector{X: 60.0, Y: 0, Z: 0}

	b := g.NewBall(ui.Stone, ui.Vector{X: 3.0, Y: 0, Z: 15.0}, false)
	b.in_flight = true
	b.speed = ui.Vector{X: -60.0, Y: 0, Z: 0}

	g.balls = append(g.balls, a, b)
	g.Update_ground()

	if !a.destroyed || !b.destroyed {
		t.Fatalf("expected head-on fast stone balls to intercept and shatter mid-air (a.destroyed=%v, b.destroyed=%v)", a.destroyed, b.destroyed)
	}
}

func TestCollision_VehicleSeparationAndRamDamage(t *testing.T) {
	g := newTestFlatGround()
	c1 := g.New_catapult_at(0, 2)
	c2 := g.New_catapult_at(1, 2)
	c1.name = "alpha"
	c2.name = "beta"

	// Place overlapping and moving head-on at high speed (closing speed = 20 m/s > RamDamageMinSpeed)
	c1.mu.Lock()
	c1.pos = ui.Vector{X: -2.0, Y: 0, Z: 0}
	c1.prevPos = c1.pos
	c1.direction = 0
	c1.left_speed_scalar = 10.0
	c1.right_speed_scalar = 10.0
	c1.mu.Unlock()

	c2.mu.Lock()
	c2.pos = ui.Vector{X: 2.0, Y: 0, Z: 0}
	c2.prevPos = c2.pos
	c2.direction = 180
	c2.left_speed_scalar = 10.0
	c2.right_speed_scalar = 10.0
	c2.mu.Unlock()

	life1Before := c1.life
	life2Before := c2.life

	g.resolveCatapultCollisions()

	dist := math.Hypot(c2.pos.X-c1.pos.X, c2.pos.Y-c1.pos.Y)
	minDist := c1.radius + c2.radius
	if dist < minDist-1e-6 {
		t.Fatalf("expected colliding vehicles to separate to >= %.2f, got %.2f", minDist, dist)
	}
	if c1.life >= life1Before || c2.life >= life2Before {
		t.Fatalf("expected high-speed head-on collision to inflict ram damage (c1: %d->%d, c2: %d->%d)",
			life1Before, c1.life, life2Before, c2.life)
	}

	// Verify dead vehicles do not block alive vehicles
	c2.mu.Lock()
	c2.alive = false
	c2.pos = ui.Vector{X: 0, Y: 0, Z: 0}
	c2.mu.Unlock()

	c1.mu.Lock()
	c1.pos = ui.Vector{X: 0.5, Y: 0, Z: 0}
	c1.mu.Unlock()

	g.resolveCatapultCollisions()
	if math.Abs(c1.pos.X-0.5) > 1e-9 {
		t.Fatalf("expected dead vehicle not to push alive vehicle, got c1.pos.X=%.3f", c1.pos.X)
	}
}
