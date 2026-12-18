package core

import (
	"testing"

	"slingo/ui"
)

func TestExpandedTerrainAndPoolGeneration(t *testing.T) {
	g := NewGround()
	g.SetSeed(42)
	g.ConfigureEnvironment("hills", false)

	snap := g.Snapshot()
	if snap.ArenaHalfSize != ArenaHalfSize || snap.ArenaHalfSize < 200 {
		t.Fatalf("expected expanded arena half size >= 200, got %v", snap.ArenaHalfSize)
	}
	if snap.Terrain == nil {
		t.Fatalf("expected terrain snapshot at tick 0")
	}
	if snap.Terrain.GridSize != TerrainGridSize {
		t.Fatalf("expected terrain grid size %d, got %d", TerrainGridSize, snap.Terrain.GridSize)
	}

	lavaCount, waterCount := 0, 0
	for _, ob := range snap.Terrain.Obstacles {
		switch ob.Kind {
		case string(ObstacleLava):
			lavaCount++
		case string(ObstacleWater):
			waterCount++
		default:
			t.Fatalf("unexpected obstacle kind: %q", ob.Kind)
		}
		if ob.Radius <= 0 {
			t.Fatalf("expected positive obstacle radius, got %v", ob.Radius)
		}
	}
	if lavaCount == 0 || waterCount == 0 {
		t.Fatalf("expected both lava and water pools, got lava=%d water=%d", lavaCount, waterCount)
	}
}

func TestLavaPoolDealsDamageAndKills(t *testing.T) {
	g := NewGround()
	g.SetSeed(7)
	g.ConfigureEnvironment("flat", false)
	g.terrain.obstacles = nil
	g.terrain.AddObstacle(TerrainObstacle{
		ID:     1,
		Kind:   ObstacleLava,
		X:      20,
		Y:      0,
		Radius: 15,
		Depth:  2.5,
	})

	cata := g.New_catapult_at(0, 2)
	cata.Bot = &noopBot{name: "victim"}
	g.Start_all_catapults()
	defer g.Stop_all_catapults()

	// Place catapult inside the lava pool
	cata.mu.Lock()
	cata.pos = ui.Vector{X: 20, Y: 0, Z: g.HeightAt(20, 0)}
	cata.life = 5
	cata.mu.Unlock()

	// Tick 1: should lose LavaDamagePerTick (2 HP -> 3 HP left) and emit lava_damage event
	g.Update_ground()
	snap := g.Snapshot()
	if _, life := cata.get_state(); life != 5-LavaDamagePerTick {
		t.Fatalf("expected life=%d after 1 tick in lava, got %d", 5-LavaDamagePerTick, life)
	}
	foundLavaEv := false
	for _, ev := range snap.Events {
		if ev.Type == "lava_damage" && ev.Target == "victim" && ev.Damage == LavaDamagePerTick {
			foundLavaEv = true
		}
	}
	if !foundLavaEv {
		t.Fatalf("expected lava_damage event in snapshot, got %+v", snap.Events)
	}
	g.Refresh_ground()

	// Tick 2 & 3: should drop to <= 0 and destroy the catapult
	for i := 0; i < 3 && cata.IsAlive(); i++ {
		g.Update_ground()
		snap = g.Snapshot()
		g.Refresh_ground()
	}
	if cata.IsAlive() {
		t.Fatalf("expected catapult to be destroyed after staying in lava")
	}
	foundDestroy := false
	for _, ev := range snap.Events {
		if ev.Type == "destroy" && ev.Target == "victim" && ev.Detail == "lava" {
			foundDestroy = true
		}
	}
	if !foundDestroy {
		t.Fatalf("expected destroy(lava) event, got %+v", snap.Events)
	}
}

func TestWaterPoolSlowsWithoutDamage(t *testing.T) {
	g := NewGround()
	g.SetSeed(9)
	g.ConfigureEnvironment("flat", false)
	g.terrain.obstacles = nil
	g.terrain.AddObstacle(TerrainObstacle{
		ID:     1,
		Kind:   ObstacleWater,
		X:      40,
		Y:      0,
		Radius: 18,
		Depth:  2.2,
	})

	normalFriction := g.FrictionAt(0, 0)
	waterFriction := g.FrictionAt(40, 0)
	if waterFriction <= normalFriction+0.5 {
		t.Fatalf("expected water friction (%v) to significantly exceed normal ground friction (%v)", waterFriction, normalFriction)
	}

	cata := g.New_catapult_at(0, 2)
	cata.Bot = &noopBot{name: "swimmer"}
	g.Start_all_catapults()
	defer g.Stop_all_catapults()

	cata.mu.Lock()
	cata.pos = ui.Vector{X: 40, Y: 0, Z: g.HeightAt(40, 0)}
	cata.life = 100
	cata.mu.Unlock()

	for i := 0; i < 5; i++ {
		g.Update_ground()
		g.Refresh_ground()
	}
	if _, life := cata.get_state(); life != 100 {
		t.Fatalf("expected water pool to deal 0 damage, got life=%d", life)
	}
}

func TestCatapultSpawnsOutsidePools(t *testing.T) {
	g := NewGround()
	g.SetSeed(12345)
	g.ConfigureEnvironment("hills", false)
	defer g.Stop_all_catapults()

	for i := 0; i < 6; i++ {
		c := g.New_catapult_at(i, 6)
		if ob := g.ObstacleAt(c.pos.X, c.pos.Y); ob != nil {
			t.Fatalf("catapult #%d spawned inside %s pool at (%.1f, %.1f)", i, ob.Kind, c.pos.X, c.pos.Y)
		}
	}
}
