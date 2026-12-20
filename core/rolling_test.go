package core

import (
	"math"
	"testing"

	"slingo/ui"
)

func TestProjectile_LandingRollsForwardAndStops(t *testing.T) {
	g := newTestFlatGround()

	// Low-angle stone shot: vertical impact speed is too small to bounce, so it transitions directly into rolling.
	ball := g.NewBall(ui.Stone, ui.Vector{X: 0, Y: 0, Z: 0.4}, false)
	ball.in_flight = true
	ball.speed = ui.Vector{X: 30.0, Y: 0, Z: -8.0}

	g.Update_ground()

	if ball.in_flight {
		t.Fatalf("expected low-angle stone ball to settle into rolling without bouncing, still in_flight (pos=%+v, speed=%+v)", ball.pos, ball.speed)
	}
	if !ball.rolling {
		t.Fatalf("expected ball to be rolling after ground touchdown (pos=%+v, speed=%+v)", ball.pos, ball.speed)
	}
	if ball.speed.X <= 0 {
		t.Fatalf("expected positive forward rolling speed, got %+v", ball.speed)
	}

	// Verify a "land" event was emitted.
	snap := g.Snapshot()
	foundLand := false
	for _, ev := range snap.Events {
		if ev.Type == "land" {
			foundLand = true
			break
		}
	}
	if !foundLand {
		t.Fatalf("expected a 'land' frame event on touchdown")
	}

	xAtLanding := ball.pos.X
	for tick := 0; tick < 100 && ball.rolling; tick++ {
		g.Refresh_ground()
		g.Update_ground()
	}

	if ball.rolling {
		t.Fatalf("expected rolling ball to eventually come to rest, still rolling at speed=%+v", ball.speed)
	}
	rollDist := ball.pos.X - xAtLanding
	if rollDist < 3.0 {
		t.Fatalf("expected ball to roll forward a noticeable distance (>= 3m), got %.2fm", rollDist)
	}
	if math.Abs(ball.pos.Z) > 1e-6 {
		t.Fatalf("expected resting ball on flat ground to have Z=0, got %.4f", ball.pos.Z)
	}
}

func TestProjectile_HighArcBounceThenRoll(t *testing.T) {
	g := newTestFlatGround()

	// High-speed plumbum descending steeply: should perform a damped bounce first, then roll and stop.
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: 0, Y: 0, Z: 1.0}, false)
	ball.in_flight = true
	ball.speed = ui.Vector{X: 35.0, Y: 0, Z: -30.0}

	g.Update_ground()

	if !ball.in_flight || ball.bounces != 1 {
		t.Fatalf("expected steep fast plumbum to bounce once (in_flight=%v, bounces=%d, speed=%+v)", ball.in_flight, ball.bounces, ball.speed)
	}
	if ball.speed.Z <= 0 {
		t.Fatalf("expected upward Z velocity after bounce, got %+v", ball.speed)
	}

	sawRolling := false
	xFirstRoll := 0.0
	for tick := 0; tick < 200; tick++ {
		g.Refresh_ground()
		g.Update_ground()
		if !ball.in_flight && ball.rolling && !sawRolling {
			sawRolling = true
			xFirstRoll = ball.pos.X
		}
		if !ball.in_flight && !ball.rolling {
			break
		}
	}

	if !sawRolling {
		t.Fatalf("expected bounced ball to transition into rolling before stopping")
	}
	if ball.in_flight || ball.rolling {
		t.Fatalf("expected ball to settle completely (in_flight=%v, rolling=%v)", ball.in_flight, ball.rolling)
	}
	if ball.pos.X <= xFirstRoll+2.0 {
		t.Fatalf("expected ball to roll forward after final touchdown (xFirstRoll=%.2f, finalX=%.2f)", xFirstRoll, ball.pos.X)
	}
}

func TestProjectile_PlumbumRollsFurtherThanStone(t *testing.T) {
	runRoll := func(mat ui.Material) float64 {
		g := newTestFlatGround()
		b := g.NewBall(mat, ui.Vector{X: 0, Y: 0, Z: 0.4}, false)
		b.in_flight = true
		b.speed = ui.Vector{X: 32.0, Y: 0, Z: -8.0}
		for tick := 0; tick < 200; tick++ {
			g.Update_ground()
			g.Refresh_ground()
			if !b.in_flight && !b.rolling {
				break
			}
		}
		return b.pos.X
	}

	stoneDist := runRoll(ui.Stone)
	plumbumDist := runRoll(ui.Plumbum)
	if plumbumDist <= stoneDist {
		t.Fatalf("expected denser smooth plumbum to roll further than stone (plumbum=%.2fm, stone=%.2fm)", plumbumDist, stoneDist)
	}
}

func TestProjectile_LiquidPoolDampsBounceAndRoll(t *testing.T) {
	g := newTestFlatGround()
	g.terrain.AddObstacle(TerrainObstacle{
		Kind:   ObstacleWater,
		X:      0,
		Y:      0,
		Z:      -0.22,
		RimZ:   0,
		Radius: 40,
		Depth:  2.4,
	})

	// High downward speed into water: should NOT bounce, and should damp quickly.
	zFloor := g.HeightAt(0, 0)
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: 0, Y: 0, Z: zFloor + 1.0}, false)
	ball.in_flight = true
	ball.speed = ui.Vector{X: 30.0, Y: 0, Z: -30.0}

	g.Update_ground()

	if ball.in_flight || ball.bounces > 0 {
		t.Fatalf("expected ball landing in water pool not to bounce (in_flight=%v, bounces=%d)", ball.in_flight, ball.bounces)
	}
	for tick := 0; tick < 100 && ball.rolling; tick++ {
		g.Refresh_ground()
		g.Update_ground()
	}
	if ball.pos.X > 10.0 {
		t.Fatalf("expected water pool to damp rolling distance quickly (< 10m), got %.2fm", ball.pos.X)
	}
}

func TestProjectile_FastRollingBallHitsCatapult(t *testing.T) {
	g := newTestFlatGround()
	target := g.New_catapult_at(0, 2)
	target.Bot = &noopBot{name: "target"}
	target.name = "target"
	target.mu.Lock()
	target.pos = ui.Vector{X: 5.0, Y: 0, Z: 0}
	target.prevPos = target.pos
	target.direction = 0
	target.aim_direction = 0
	target.mu.Unlock()

	// Fast rolling ball should inflict damage and stop.
	fastBall := g.NewBall(ui.Plumbum, ui.Vector{X: 0.5, Y: 0, Z: 0}, false)
	fastBall.rolling = true
	fastBall.speed = ui.Vector{X: 20.0, Y: 0, Z: 0}

	lifeBefore := target.life
	g.Update_ground()

	if target.life >= lifeBefore {
		t.Fatalf("expected fast rolling ball to hit target and reduce life from %d, got %d", lifeBefore, target.life)
	}
	if fastBall.rolling {
		t.Fatalf("expected rolling ball to stop after hitting target")
	}

	// Slow rolling ball below BallRollHitMinSpeed should not damage target.
	lifeAfterFast := target.life
	slowBall := g.NewBall(ui.Plumbum, ui.Vector{X: 1.5, Y: 0, Z: 0}, false)
	slowBall.rolling = true
	slowBall.speed = ui.Vector{X: BallRollHitMinSpeed - 1.0, Y: 0, Z: 0}

	g.Refresh_ground()
	g.Update_ground()

	if target.life != lifeAfterFast {
		t.Fatalf("expected slow rolling ball not to damage target (life %d -> %d)", lifeAfterFast, target.life)
	}
}

func TestProjectile_RollingFollowsHillSlope(t *testing.T) {
	g := NewGround()
	g.SetSeed(7)
	g.ConfigureEnvironment("flat", false)
	// Add a clean steep hill centered at (0, 0) so slope at (10, 0) points downhill toward +X.
	g.terrain.flat = false
	g.terrain.hills = []gaussianHill{{cx: 0, cy: 0, height: 22.0, sigma: 12.0}}

	startX := 10.0
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: startX, Y: 0, Z: g.HeightAt(startX, 0)}, false)
	ball.rolling = true
	ball.speed = ui.Vector{X: 1.0, Y: 0, Z: 0}

	for tick := 0; tick < 30; tick++ {
		g.Update_ground()
		g.Refresh_ground()
	}

	if ball.pos.X <= startX+5.0 {
		t.Fatalf("expected ball on steep downhill slope to accelerate and roll downhill (+X), startX=%.2f endX=%.2f", startX, ball.pos.X)
	}
}
