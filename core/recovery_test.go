package core

import "testing"

func TestEnergyRegenDisabledAndFractional(t *testing.T) {
	// 1. Energy regeneration disabled (0)
	g := NewGround()
	g.ConfigureRecovery(0, true, RepairEnergyPerLife)
	cata := g.New_catapult()
	defer g.Stop_all_catapults()

	cata.mu.Lock()
	cata.energy = 50
	cata.mu.Unlock()

	for i := 0; i < 10; i++ {
		g.Refresh_ground()
	}
	if energy, _ := cata.get_state(); energy != 50 {
		t.Fatalf("expected energy to remain 50 when regen=0, got %d", energy)
	}

	// 2. Fractional energy regeneration (0.5 per tick -> +1 every 2 ticks)
	g.ConfigureRecovery(0.5, true, RepairEnergyPerLife)
	g.Refresh_ground()
	if energy, _ := cata.get_state(); energy != 50 {
		t.Fatalf("expected energy=50 after 1 tick at 0.5/tick, got %d", energy)
	}
	g.Refresh_ground()
	if energy, _ := cata.get_state(); energy != 51 {
		t.Fatalf("expected energy=51 after 2 ticks at 0.5/tick, got %d", energy)
	}

	// 3. Capped at capacity_energy with no carry overflow banking
	cata.mu.Lock()
	cata.energy = cata.capacity_energy
	cata.mu.Unlock()
	g.Refresh_ground()
	if cata.energyRegenCarry != 0 {
		t.Fatalf("expected carry reset to 0 when at full energy, got %v", cata.energyRegenCarry)
	}
}

func TestRepairDisabledAndCustomCost(t *testing.T) {
	g := NewGround()
	g.ConfigureRecovery(0, false, RepairEnergyPerLife)
	cata := g.New_catapult()
	defer g.Stop_all_catapults()

	cata.mu.Lock()
	cata.life = 60
	cata.energy = 80
	cata.mu.Unlock()

	if ok := cata.repair(10); ok {
		t.Fatalf("expected repair to fail when repairEnabled=false")
	}
	if energy, life := cata.get_state(); energy != 80 || life != 60 {
		t.Fatalf("expected state unchanged (80, 60) when repair disabled, got (%d, %d)", energy, life)
	}

	// Enable repair with custom cost = 5 energy per life point
	g.ConfigureRecovery(0, true, 5)
	if ok := cata.repair(10); !ok {
		t.Fatalf("expected repair(10) to succeed with energy=80 and cost=5/HP")
	}
	if energy, life := cata.get_state(); energy != 30 || life != 70 {
		t.Fatalf("expected state (30, 70) after repair(10) at cost 5/HP, got (%d, %d)", energy, life)
	}

	// Insufficient energy for next repair(10) (needs 50, has 30)
	if ok := cata.repair(10); ok {
		t.Fatalf("expected repair(10) to fail with insufficient energy")
	}
	if energy, life := cata.get_state(); energy != 30 || life != 70 {
		t.Fatalf("expected state unchanged (30, 70) after failed repair, got (%d, %d)", energy, life)
	}
}
