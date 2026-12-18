package sdk

import (
	"math"
	"testing"

	"slingo/ui"
)

func TestSteerTowardsReverseGear(t *testing.T) {
	pos := ui.Vector{X: 0, Y: 0}
	// Facing East (0 deg), target directly West (180 deg) -> should drive full reverse
	lf, rf := SteerTowards(pos, 0, ui.Vector{X: -30, Y: 0}, 200)
	if lf >= 0 || rf >= 0 {
		t.Fatalf("expected negative wheel forces for reverse gear, got lf=%.1f rf=%.1f", lf, rf)
	}
	if math.Abs(lf+200) > 1e-6 || math.Abs(rf+200) > 1e-6 {
		t.Fatalf("expected full reverse (-200, -200), got (%.1f, %.1f)", lf, rf)
	}

	// Facing East (0 deg), target directly East -> full forward
	lf, rf = SteerTowards(pos, 0, ui.Vector{X: 30, Y: 0}, 200)
	if math.Abs(lf-200) > 1e-6 || math.Abs(rf-200) > 1e-6 {
		t.Fatalf("expected full forward (200, 200), got (%.1f, %.1f)", lf, rf)
	}
}

func TestComputeEvadePointAvoidsWallAndImpact(t *testing.T) {
	// Near east wall (X=148), shell flying North toward our position
	pos := ui.Vector{X: 148, Y: 0}
	threat := &ui.Pill{
		Pos:   ui.Vector{X: 148, Y: -30, Z: 10},
		Speed: ui.Vector{X: 0, Y: 20, Z: 5},
	}
	impact := ui.Vector{X: 148, Y: 0}
	evade := ComputeEvadePoint(pos, 180, threat, impact, nil)
	if evade.X >= pos.X {
		t.Fatalf("expected evade point to move inward away from east wall, got (%.1f, %.1f)", evade.X, evade.Y)
	}
	if Dist2D(evade, impact) < 15.0 {
		t.Fatalf("expected evade point well away from impact, dist=%.1f", Dist2D(evade, impact))
	}
}

func TestCrossfireAndSafeRetreat(t *testing.T) {
	pos := ui.Vector{X: 0, Y: 0}
	enemies := []*ui.Sling{
		{Pos: ui.Vector{X: 35, Y: 10}, Life: 140},
		{Pos: ui.Vector{X: 30, Y: -15}, Life: 45},
	}
	if !IsUnderCrossfire(pos, enemies, 70) {
		t.Fatalf("expected crossfire detection with 2 enemies within 70m")
	}
	retreat := ComputeSafeRetreatPoint(pos, enemies, nil)
	if retreat.X >= 0 {
		t.Fatalf("expected retreat westward away from east-side enemies, got (%.1f, %.1f)", retreat.X, retreat.Y)
	}

	target, _ := PickOpportunisticTarget(pos, enemies, 20, 100)
	if target == nil || target.Life != 45 {
		t.Fatalf("expected opportunistic target to favor low-HP enemy (life=45), got %+v", target)
	}
}
