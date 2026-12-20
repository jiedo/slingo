package core

import (
	"testing"

	"slingo/ui"
)

func TestAmmoPackAutoPickupRefillsToFull(t *testing.T) {
	g := NewGround()
	g.SetSeed(42)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureAmmoPacks(true, 0, DefaultAmmoPackMax, DefaultAmmoPackRespawnTicks)

	cata := g.New_catapult()
	defer g.Stop_all_catapults()

	// Empty the catapult's ammo completely and set energy to 0 to confirm zero-energy auto pickup
	cata.mu.Lock()
	for _, b := range cata.balls {
		b.destroyed = true
	}
	cata.balls = cata.balls[:0]
	cata.load_slot = nil
	cata.energy = 0
	pos := cata.pos
	cata.mu.Unlock()

	pack := g.SpawnAmmoPack(ui.Vector{X: pos.X + 1.0, Y: pos.Y})
	if len(g.Snapshot().AmmoPacks) != 1 {
		t.Fatalf("expected 1 ammo pack in snapshot before pickup, got %d", len(g.Snapshot().AmmoPacks))
	}

	g.Update_ground()

	if !pack.consumed {
		t.Fatalf("expected ammo pack to be consumed when catapult touches it")
	}

	pb, st := cata.get_cartridge()
	if pb < InitialPlumbumCount || st < InitialStoneCount {
		t.Fatalf("expected at least initial ammo (%dPb, %dSt), got (%dPb, %dSt)", InitialPlumbumCount, InitialStoneCount, pb, st)
	}

	cata.mu.RLock()
	usedW := cata.UsedWeight()
	usedS := cata.UsedSize()
	capW := cata.capacity_weight
	capS := cata.capacity_size
	cata.mu.RUnlock()

	if usedW > capW || usedS > capS {
		t.Fatalf("ammo refill exceeded capacity: weight=%d/%d size=%d/%d", usedW, capW, usedS, capS)
	}
	// Neither another plumbum nor another stone should fit (refilled to full)
	if usedW+PlumbumWeight <= capW && usedS+PlumbumSize <= capS {
		t.Fatalf("expected ammo to be filled to full, but another plumbum still fits: weight=%d/%d size=%d/%d", usedW, capW, usedS, capS)
	}
	if usedW+StoneWeight <= capW && usedS+StoneSize <= capS {
		t.Fatalf("expected ammo to be filled to full, but another stone still fits: weight=%d/%d size=%d/%d", usedW, capW, usedS, capS)
	}

	// Verify pickup_ammo event was recorded
	snap := g.Snapshot()
	if len(snap.AmmoPacks) != 0 {
		t.Fatalf("expected 0 unconsumed ammo packs in snapshot after pickup, got %d", len(snap.AmmoPacks))
	}
	foundEv := false
	for _, ev := range snap.Events {
		if ev.Type == "pickup_ammo" {
			foundEv = true
			if ev.Damage != pb+st {
				t.Errorf("expected pickup_ammo event Damage=%d, got %d", pb+st, ev.Damage)
			}
		}
	}
	if !foundEv {
		t.Fatalf("expected pickup_ammo event in snapshot")
	}

	// Touching another ammo pack while already full should NOT consume it
	pack2 := g.SpawnAmmoPack(ui.Vector{X: pos.X + 0.5, Y: pos.Y})
	g.Update_ground()
	if pack2.consumed {
		t.Fatalf("expected ammo pack NOT to be consumed when catapult is already at full capacity")
	}
}

func TestAmmoPackDensityAndRespawn(t *testing.T) {
	g := NewGround()
	g.SetSeed(99)
	g.ConfigureEnvironment("hills", false)
	g.ConfigureBunkers(1)
	g.ConfigureEnergyPacks(true, DefaultEnergyPackCount, DefaultEnergyPackMax, DefaultEnergyPackAmount, DefaultEnergyPackRespawnTicks)
	g.ConfigureAmmoPacks(true, DefaultAmmoPackCount, DefaultAmmoPackMax, 10)

	if len(g.ammoPacks) != DefaultAmmoPackCount {
		t.Fatalf("expected %d initial ammo packs, got %d", DefaultAmmoPackCount, len(g.ammoPacks))
	}
	if len(g.ammoPacks) != len(g.energyPacks) {
		t.Fatalf("expected ammo pack count (%d) to match energy pack density (%d)", len(g.ammoPacks), len(g.energyPacks))
	}

	// Consume one pack and advance ticks to verify compaction and respawn
	g.ammoPacks[0].consumed = true
	g.Refresh_ground()
	if len(g.ammoPacks) != DefaultAmmoPackCount-1 {
		t.Fatalf("expected %d ammo packs after compaction, got %d", DefaultAmmoPackCount-1, len(g.ammoPacks))
	}

	for i := 0; i < 10; i++ {
		g.Refresh_ground()
	}
	if len(g.ammoPacks) != DefaultAmmoPackCount {
		t.Fatalf("expected ammo pack to respawn back to %d, got %d", DefaultAmmoPackCount, len(g.ammoPacks))
	}
}

func TestInitialVehicleAmmoCapacityAndLoadout(t *testing.T) {
	g := NewGround()
	g.SetSeed(7)
	g.ConfigureEnvironment("flat", false)

	cata := g.New_catapult()
	defer g.Stop_all_catapults()

	pb, st := cata.get_cartridge()
	if pb != InitialPlumbumCount || st != InitialStoneCount {
		t.Fatalf("expected initial ammo (%dPb, %dSt), got (%dPb, %dSt)", InitialPlumbumCount, InitialStoneCount, pb, st)
	}
	if pb+st < 16 {
		t.Fatalf("expected initial vehicle ammo to be at least doubled (>=16), got %d", pb+st)
	}

	cata.mu.RLock()
	usedW := cata.UsedWeight()
	usedS := cata.UsedSize()
	capW := cata.capacity_weight
	capS := cata.capacity_size
	cata.mu.RUnlock()

	if capW != DefaultCapacityWeight || capS != DefaultCapacitySize {
		t.Fatalf("unexpected capacity (%dW, %dS), want (%dW, %dS)", capW, capS, DefaultCapacityWeight, DefaultCapacitySize)
	}
	if usedW > capW || usedS > capS {
		t.Fatalf("initial ammo exceeds vehicle capacity: weight=%d/%d size=%d/%d", usedW, capW, usedS, capS)
	}
}
