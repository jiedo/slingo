package core

import (
	"math"
	"testing"

	"slingo/ui"
)

func TestConfigureBunkersAndTerrainFlattening(t *testing.T) {
	g := NewGround()
	g.SetSeed(42)
	g.ConfigureEnvironment("hills", false)
	g.ConfigureBunkers(2)

	if len(g.Bunkers()) != 2 {
		t.Fatalf("expected 2 bunkers, got %d", len(g.Bunkers()))
	}

	for _, b := range g.Bunkers() {
		// Floor across interior should be completely level at Center.Z
		for _, off := range [][2]float64{{0, 0}, {10, -10}, {-15, 12}, {20, 20}} {
			h := g.HeightAt(b.Center.X+off[0], b.Center.Y+off[1])
			if math.Abs(h-b.Center.Z) > 0.05 {
				t.Errorf("bunker %s interior height at offset %v = %.2f, want %.2f", b.Name, off, h, b.Center.Z)
			}
		}
		// No lava/water pool should overlap the bunker interior
		if ob := g.ObstacleAt(b.Center.X, b.Center.Y); ob != nil {
			t.Errorf("bunker %s center overlaps obstacle %v", b.Name, ob.Kind)
		}
		if len(b.Turrets) != 8 {
			t.Errorf("bunker %s expected 8 turrets, got %d", b.Name, len(b.Turrets))
		}
	}

	// Configuring 0 bunkers clears them
	g.ConfigureBunkers(0)
	if len(g.Bunkers()) != 0 {
		t.Fatalf("expected 0 bunkers after reset, got %d", len(g.Bunkers()))
	}
}

func TestBunkerGateBlocksVehicleUntilBreached(t *testing.T) {
	g := NewGround()
	g.SetSeed(7)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	var eastGate *BunkerSegment
	for _, seg := range b.Segments {
		if seg.Kind == BunkerSegGate && seg.MinX > b.Center.X {
			eastGate = seg
			break
		}
	}
	if eastGate == nil {
		t.Fatalf("expected east blast gate on bunker")
	}

	cata := g.New_catapult_at(0, 2)
	// Place catapult trying to penetrate the east gate from outside
	cata.mu.Lock()
	cata.pos = ui.Vector{X: eastGate.MaxX + 1.0, Y: 0, Z: 0}
	cata.prevPos = cata.pos
	cata.mu.Unlock()

	g.resolveBunkerVehicleCollisions()

	cata.mu.RLock()
	pushedX := cata.pos.X
	r := cata.collisionProfile.MoveRadius
	cata.mu.RUnlock()

	if pushedX < eastGate.MaxX+r-0.05 {
		t.Fatalf("intact gate should push vehicle out to >= %.2f, got %.2f", eastGate.MaxX+r, pushedX)
	}

	// Now breach the gate and verify vehicle can drive right through the opening
	eastGate.Destroyed = true
	eastGate.HP = 0

	cata.mu.Lock()
	cata.pos = ui.Vector{X: (eastGate.MinX + eastGate.MaxX) * 0.5, Y: 0, Z: 0}
	cata.mu.Unlock()
	g.resolveBunkerVehicleCollisions()

	cata.mu.RLock()
	insideX := cata.pos.X
	cata.mu.RUnlock()
	if math.Abs(insideX-(eastGate.MinX+eastGate.MaxX)*0.5) > 0.1 {
		t.Fatalf("breached gate should allow vehicle passage, but pos.X shifted to %.2f", insideX)
	}
}

func TestBunkerRoofBlocksHighArcCoreShot(t *testing.T) {
	g := NewGround()
	g.SetSeed(11)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	core := b.CoreSegment()
	if core == nil {
		t.Fatalf("expected core segment")
	}
	initialCoreHP := core.HP

	// Drop a high-arc plumbum shell straight down from above the roof toward the core
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 18.0}, false)
	ball.in_flight = true
	ball.prevPos = ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 18.0}
	ball.pos = ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 4.0}
	ball.speed = ui.Vector{X: 0, Y: 0, Z: -45.0}

	g.resolveBunkerProjectileHits()

	if core.HP != initialCoreHP {
		t.Fatalf("overhead roof should shield core from vertical shell: core HP changed %d -> %d", initialCoreHP, core.HP)
	}
	if ball.in_flight {
		t.Fatalf("shell should have stopped on the roof canopy")
	}
}

func TestBunkerCoreCaptureRestoresCoreAndTurretsAndBuffsAttacker(t *testing.T) {
	g := NewGround()
	g.SetSeed(19)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	core := b.CoreSegment()
	core.HP = 10 // low HP so a single direct shot captures it

	// Destroy two turrets beforehand to verify capture restores ALL turrets
	b.Turrets[0].Alive = false
	b.Turrets[0].HP = 0
	b.Turrets[1].Alive = false
	b.Turrets[1].HP = 0

	attacker := g.New_catapult_at(0, 2)
	attacker.mu.Lock()
	attacker.name = "raider-1"
	attacker.playerID = "human-1"
	attacker.life = 90
	attacker.energy = 40
	initMaxLife := attacker.max_life
	initMaxEnergy := attacker.capacity_energy
	attacker.mu.Unlock()

	packsBefore := len(g.energyPacks)

	// Fire a direct horizontal shot from inside the core chamber into the core
	ball := g.NewBall(ui.Plumbum, ui.Vector{X: b.Center.X + 8.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}, false)
	ball.in_flight = true
	ball.owner = attacker
	ball.prevPos = ui.Vector{X: b.Center.X + 8.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ball.pos = ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ball.speed = ui.Vector{X: -55.0, Y: 0, Z: 0}

	g.resolveBunkerProjectileHits()

	if b.Destroyed {
		t.Fatalf("captured bunker should remain active (Destroyed=false)")
	}
	if !b.Captured {
		t.Fatalf("expected bunker to be marked Captured=true")
	}
	if b.OwnerName != "raider-1" || b.OwnerPlayerID != "human-1" {
		t.Fatalf("expected Owner=(raider-1, human-1), got (%q, %q)", b.OwnerName, b.OwnerPlayerID)
	}
	if core.Destroyed || core.HP != core.MaxHP {
		t.Fatalf("expected core to reload to full HP (%d), got destroyed=%v hp=%d", core.MaxHP, core.Destroyed, core.HP)
	}
	// All turrets should be restored to full operational HP
	for _, tur := range b.Turrets {
		if !tur.Alive || tur.HP != tur.MaxHP {
			t.Errorf("turret %s should be restored after capture: alive=%v hp=%d/%d", tur.ID, tur.Alive, tur.HP, tur.MaxHP)
		}
	}
	// Loot packs spawned
	if len(g.energyPacks) < packsBefore+4 {
		t.Errorf("expected at least 4 loot energy packs, before=%d after=%d", packsBefore, len(g.energyPacks))
	}
	// Conqueror buff applied
	attacker.mu.RLock()
	gotMaxLife := attacker.max_life
	gotLife := attacker.life
	gotMaxEnergy := attacker.capacity_energy
	gotEnergy := attacker.energy
	attacker.mu.RUnlock()

	if gotMaxLife != initMaxLife+BunkerRewardMaxLifeBonus {
		t.Errorf("max_life=%d, want %d", gotMaxLife, initMaxLife+BunkerRewardMaxLifeBonus)
	}
	if gotLife <= 90 {
		t.Errorf("expected attacker heal, life=%d", gotLife)
	}
	if gotMaxEnergy != initMaxEnergy+BunkerRewardMaxEnergyBonus {
		t.Errorf("capacity_energy=%d, want %d", gotMaxEnergy, initMaxEnergy+BunkerRewardMaxEnergyBonus)
	}
	if gotEnergy <= 40 {
		t.Errorf("expected attacker energy refill, energy=%d", gotEnergy)
	}
}

func TestCapturedBunkerFriendlyFireAndAlliedScan(t *testing.T) {
	g := NewGround()
	g.SetSeed(53)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	b.Captured = true
	b.OwnerName = "Player-1"
	b.OwnerPlayerID = "human-1"

	// Owner standing right inside the core chamber within laser range
	owner := g.New_catapult_at(0, 3)
	owner.mu.Lock()
	owner.name = "Player-1"
	owner.playerID = "human-1"
	owner.pos = ui.Vector{X: b.Center.X + 6.0, Y: b.Center.Y + 6.0, Z: b.Center.Z}
	ownerLifeBefore := owner.life
	owner.mu.Unlock()

	// Allied tank deployed from this bunker
	ally := g.New_catapult_at(1, 3)
	ally.mu.Lock()
	ally.name = "铁拳·突击"
	ally.ownerName = "Player-1"
	ally.ownerPlayerID = "human-1"
	ally.fromBunkerID = b.ID
	ally.pos = ui.Vector{X: b.Center.X + 8.0, Y: b.Center.Y - 6.0, Z: b.Center.Z}
	allyLifeBefore := ally.life
	ally.mu.Unlock()

	// Enemy tank outside within autocannon/mortar range
	enemy := g.New_catapult_at(2, 3)
	enemy.mu.Lock()
	enemy.name = "enemy-bot"
	enemy.pos = ui.Vector{X: b.Center.X + 10.0, Y: b.Center.Y, Z: b.Center.Z}
	enemyLifeBefore := enemy.life
	enemy.mu.Unlock()

	for _, tur := range b.Turrets {
		tur.CooldownRemain = 0
	}
	g.updateBunkers()

	owner.mu.RLock()
	ownerLifeAfter := owner.life
	owner.mu.RUnlock()
	ally.mu.RLock()
	allyLifeAfter := ally.life
	ally.mu.RUnlock()
	enemy.mu.RLock()
	enemyLifeAfter := enemy.life
	enemy.mu.RUnlock()

	if ownerLifeAfter != ownerLifeBefore {
		t.Errorf("captured bunker should NOT shoot owner: life %d -> %d", ownerLifeBefore, ownerLifeAfter)
	}
	if allyLifeAfter != allyLifeBefore {
		t.Errorf("captured bunker should NOT shoot allied vehicle: life %d -> %d", allyLifeBefore, allyLifeAfter)
	}
	if enemyLifeAfter >= enemyLifeBefore {
		t.Errorf("captured bunker SHOULD shoot enemy vehicle: life %d -> %d", enemyLifeBefore, enemyLifeAfter)
	}

	// Verify allied vehicle scan skips owner and own bunker, but sees enemy
	_, foundCatas, _, _, foundBunkers := g.scan(ally, ally.pos, 0, 360, 200)
	for _, c := range foundCatas {
		if c == owner {
			t.Errorf("allied vehicle scan must NOT report owner as hostile target")
		}
	}
	if len(foundCatas) != 1 || foundCatas[0] != enemy {
		t.Errorf("allied vehicle scan expected only enemy, got %d targets", len(foundCatas))
	}
	if len(foundBunkers) != 0 {
		t.Errorf("allied vehicle scan must NOT report own captured bunker as hostile target, got %d", len(foundBunkers))
	}

	// Killing enemy while owner + ally + owned bunker remain -> Victory for Player-1!
	enemy.kill()
	if !g.IsGameOver() {
		t.Fatalf("expected match to end in victory when only owner + allies + owned bunker remain")
	}
	if w := g.WinnerName(); w != "Player-1" {
		t.Fatalf("expected WinnerName=Player-1, got %q", w)
	}
}

func TestBunkerDefenseWeaponsEngageTargets(t *testing.T) {
	g := NewGround()
	g.SetSeed(23)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	// Zero all turret cooldowns so they fire immediately on update
	for _, tur := range b.Turrets {
		tur.CooldownRemain = 0
	}

	// 1. Place a target at mortar & autocannon range outside the East gate
	outerCata := g.New_catapult_at(0, 2)
	outerCata.mu.Lock()
	outerCata.pos = ui.Vector{X: b.Center.X + 75.0, Y: b.Center.Y + 12.0, Z: b.Center.Z}
	outerCata.mu.Unlock()

	// 2. Place an intruder right inside the core chamber within laser range
	innerCata := g.New_catapult_at(1, 2)
	innerCata.mu.Lock()
	innerCata.pos = ui.Vector{X: b.Center.X + 8.0, Y: b.Center.Y + 8.0, Z: b.Center.Z}
	innerLifeBefore := innerCata.life
	innerCata.mu.Unlock()

	// 3. Spawn an incoming high-arc shell heading toward the bunker for the interceptor turret
	incoming := g.NewBall(ui.Stone, ui.Vector{X: b.Center.X - 70.0, Y: b.Center.Y + 70.0, Z: 35.0}, false)
	incoming.in_flight = true
	incoming.speed = ui.Vector{X: 35.0, Y: -35.0, Z: 10.0}

	g.updateBunkers()

	if len(g.mortarWarnings) == 0 {
		t.Errorf("expected mortar turret to fire and create a mortar warning")
	}
	if len(g.bunkerLaserBeams) == 0 {
		t.Errorf("expected inner laser turret to fire at intruder")
	}
	innerCata.mu.RLock()
	innerLifeAfter := innerCata.life
	innerCata.mu.RUnlock()
	if innerLifeAfter >= innerLifeBefore {
		t.Errorf("expected inner laser to damage intruder: before=%d after=%d", innerLifeBefore, innerLifeAfter)
	}

	foundInterceptor := false
	for _, ball := range g.balls {
		if ball != nil && ball.isInterceptor && ball.in_flight {
			foundInterceptor = true
			break
		}
	}
	if !foundInterceptor {
		t.Errorf("expected point-defense interceptor turret to launch an intercept shell")
	}

	// Verify snapshot includes bunkers, mortar warnings, and laser beams
	snap := g.Snapshot()
	if len(snap.Bunkers) != 1 {
		t.Errorf("snapshot expected 1 bunker, got %d", len(snap.Bunkers))
	}
	if len(snap.MortarWarnings) == 0 {
		t.Errorf("snapshot expected mortar warnings")
	}
	if len(snap.LaserBeams) == 0 {
		t.Errorf("snapshot expected laser beams")
	}
}

func TestBunkerShellsDropIntactAndArePickable(t *testing.T) {
	g := NewGround()
	g.SetSeed(31)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]

	// 1. Bunker mortar shell hits ground: should apply splash, clear bunker flags, and remain pickable (not destroyed)
	mortar := g.NewBall(ui.Plumbum, ui.Vector{X: 120, Y: 0, Z: 2.0}, false)
	mortar.in_flight = true
	mortar.bunkerOwnerID = b.ID
	mortar.isMortar = true
	mortar.splashRadius = BunkerMortarSplashRadius
	mortar.splashDamage = BunkerMortarSplashDamage
	mortar.weight = 30
	mortar.radius = 0.55
	mortar.prevPos = ui.Vector{X: 118, Y: 0, Z: 2.0}
	mortar.pos = ui.Vector{X: 120, Y: 0, Z: -0.5}
	mortar.speed = ui.Vector{X: 2.0, Y: 0, Z: -4.0}

	// 2. Bunker autocannon stone hits ground: should also remain intact and pickable
	autoRound := g.NewBall(ui.Stone, ui.Vector{X: 121, Y: 1, Z: 2.0}, false)
	autoRound.in_flight = true
	autoRound.bunkerOwnerID = b.ID
	autoRound.weight = 6
	autoRound.radius = 0.35
	autoRound.prevPos = ui.Vector{X: 119, Y: 1, Z: 2.0}
	autoRound.pos = ui.Vector{X: 121, Y: 1, Z: -0.5}
	autoRound.speed = ui.Vector{X: 2.0, Y: 0, Z: -4.0}

	g.resolveGroundImpacts()

	if mortar.destroyed {
		t.Fatalf("bunker mortar shell should not be destroyed on ground impact")
	}
	if mortar.bunkerOwnerID != 0 || mortar.isMortar {
		t.Fatalf("bunker mortar flags should be cleared on impact: owner=%d isMortar=%v", mortar.bunkerOwnerID, mortar.isMortar)
	}
	if mortar.weight != PlumbumWeight {
		t.Fatalf("landed mortar weight=%d, want standard PlumbumWeight=%d", mortar.weight, PlumbumWeight)
	}

	if autoRound.destroyed {
		t.Fatalf("bunker autocannon round should not be destroyed on ground impact")
	}
	if autoRound.bunkerOwnerID != 0 {
		t.Fatalf("bunker autocannon owner flag should be cleared on impact: owner=%d", autoRound.bunkerOwnerID)
	}
	if autoRound.weight != StoneWeight {
		t.Fatalf("landed autocannon weight=%d, want standard StoneWeight=%d", autoRound.weight, StoneWeight)
	}

	// Verify a player standing nearby can pick up both landed bunker shells
	cata := g.New_catapult_at(0, 2)
	cata.mu.Lock()
	cata.pos = ui.Vector{X: 120, Y: 0, Z: 0}
	cata.balls = cata.balls[:0]
	cata.load_slot = nil
	cata.energy = 100
	cata.mu.Unlock()

	if got := cata.pick_up(ui.Plumbum, 1); got != 1 {
		t.Fatalf("expected to pick up 1 landed bunker mortar plumbum, got %d", got)
	}
	if got := cata.pick_up(ui.Stone, 1); got != 1 {
		t.Fatalf("expected to pick up 1 landed bunker autocannon stone, got %d", got)
	}
}

func TestIsGameOverRespectsActiveBunkers(t *testing.T) {
	g := NewGround()
	g.SetSeed(37)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	c1 := g.New_catapult_at(0, 2)
	c2 := g.New_catapult_at(1, 2)

	if g.IsGameOver() {
		t.Fatalf("match should not be over with 2 alive players and 1 active bunker")
	}

	// Kill all other players leaving only 1 survivor while bunker is still standing
	c2.kill()
	if g.IsGameOver() {
		t.Fatalf("match must NOT end/pause when 1 player survives and an active bunker remains")
	}

	// Destroying the bunker should now complete the match with c1 as winner
	b := g.Bunkers()[0]
	b.Destroyed = true
	if !g.IsGameOver() {
		t.Fatalf("match should end once only 1 player survives and all bunkers are destroyed")
	}
	snap := g.Snapshot()
	if !snap.GameOver || snap.Winner != c1.name {
		t.Fatalf("expected GameOver=true and Winner=%q, got GameOver=%v Winner=%q", c1.name, snap.GameOver, snap.Winner)
	}

	// If the last survivor dies while a bunker is still active, match should end
	b.Destroyed = false
	c1.kill()
	if !g.IsGameOver() {
		t.Fatalf("match should end when all players are dead even if a bunker remains")
	}
}

func TestVehicleRespawnAndDeathRespawnCounters(t *testing.T) {
	g := NewGround()
	g.SetSeed(61)
	g.ConfigureEnvironment("flat", false)
	g.SetRespawnEnabled(true)

	c := g.New_catapult_at(0, 2)
	c.kill()

	if c.IsAlive() {
		t.Fatalf("expected catapult dead immediately after kill")
	}
	if g.IsGameOver() {
		t.Fatalf("match should NOT be game over when respawn is enabled")
	}

	snapDead := g.Snapshot()
	if snapDead.Catapults[0].Deaths != 1 || snapDead.Catapults[0].Respawns != 0 {
		t.Fatalf("expected deaths=1 respawns=0 after death, got deaths=%d respawns=%d",
			snapDead.Catapults[0].Deaths, snapDead.Catapults[0].Respawns)
	}
	if snapDead.Catapults[0].RespawnTicks != RespawnDelayTicks {
		t.Fatalf("expected respawn_ticks=%d, got %d", RespawnDelayTicks, snapDead.Catapults[0].RespawnTicks)
	}

	// Step through respawn delay
	for i := 0; i < RespawnDelayTicks; i++ {
		g.processRespawns()
	}

	if !c.IsAlive() {
		t.Fatalf("expected catapult to respawn after %d ticks", RespawnDelayTicks)
	}
	snapAlive := g.Snapshot()
	if snapAlive.Catapults[0].Deaths != 1 || snapAlive.Catapults[0].Respawns != 1 {
		t.Fatalf("expected deaths=1 respawns=1 after respawn, got deaths=%d respawns=%d",
			snapAlive.Catapults[0].Deaths, snapAlive.Catapults[0].Respawns)
	}
	if snapAlive.Catapults[0].Life != DefaultMaxLife {
		t.Fatalf("expected full life %d after respawn, got %d", DefaultMaxLife, snapAlive.Catapults[0].Life)
	}
}

func TestBunkerRecaptureTransfersProtectionAndDeployClearance(t *testing.T) {
	g := NewGround()
	g.SetSeed(73)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	core := b.CoreSegment()

	botA := g.New_catapult_at(0, 2)
	botA.mu.Lock()
	botA.name = "bot-A"
	botA.pos = ui.Vector{X: b.Center.X + 8.0, Y: b.Center.Y, Z: b.Center.Z}
	botA.mu.Unlock()

	botB := g.New_catapult_at(1, 2)
	botB.mu.Lock()
	botB.name = "bot-B"
	botB.pos = ui.Vector{X: b.Center.X - 8.0, Y: b.Center.Y, Z: b.Center.Z}
	botB.mu.Unlock()

	// 1. bot-A captures bunker
	core.HP = 5
	ballA := g.NewBall(ui.Plumbum, ui.Vector{X: b.Center.X + 6.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}, false)
	ballA.in_flight = true
	ballA.owner = botA
	ballA.prevPos = ui.Vector{X: b.Center.X + 6.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ballA.pos = ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ballA.speed = ui.Vector{X: -55.0, Y: 0, Z: 0}
	g.resolveBunkerProjectileHits()

	if !b.Captured || b.OwnerName != "bot-A" {
		t.Fatalf("expected bot-A to capture bunker, got captured=%v owner=%q", b.Captured, b.OwnerName)
	}

	// Verify deploy position is well clear outside the bunker walls (never inside walls!)
	deployPos, _ := g.ChooseBunkerDeployPos(b)
	if g.IsPointInsideAnyBunker(deployPos.X, deployPos.Y, 4.0) {
		t.Fatalf("deployed allied vehicle spawned too close/inside bunker walls: (%.1f, %.1f)", deployPos.X, deployPos.Y)
	}

	// 2. bot-B recaptures bunker from bot-A -> bunker now protects bot-B and shoots bot-A
	core.HP = 5
	ballB := g.NewBall(ui.Plumbum, ui.Vector{X: b.Center.X - 6.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}, false)
	ballB.in_flight = true
	ballB.owner = botB
	ballB.prevPos = ui.Vector{X: b.Center.X - 6.0, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ballB.pos = ui.Vector{X: b.Center.X, Y: b.Center.Y, Z: b.Center.Z + 3.0}
	ballB.speed = ui.Vector{X: 55.0, Y: 0, Z: 0}
	g.resolveBunkerProjectileHits()

	if !b.Captured || b.OwnerName != "bot-B" {
		t.Fatalf("expected bot-B to recapture bunker, got captured=%v owner=%q", b.Captured, b.OwnerName)
	}

	for _, tur := range b.Turrets {
		tur.CooldownRemain = 0
	}
	botA.mu.RLock()
	aBefore := botA.life
	botA.mu.RUnlock()
	botB.mu.RLock()
	bBefore := botB.life
	botB.mu.RUnlock()

	g.updateBunkers()

	botA.mu.RLock()
	aAfter := botA.life
	botA.mu.RUnlock()
	botB.mu.RLock()
	bAfter := botB.life
	botB.mu.RUnlock()

	if bAfter != bBefore {
		t.Errorf("recaptured bunker must protect new owner bot-B: life %d -> %d", bBefore, bAfter)
	}
	if aAfter >= aBefore {
		t.Errorf("recaptured bunker must attack previous owner bot-A: life %d -> %d", aBefore, aAfter)
	}
}

func TestCapturedGateAutoOpensForAlliesAndBunkerRepairMenu(t *testing.T) {
	g := NewGround()
	g.SetSeed(89)
	g.ConfigureEnvironment("flat", false)
	g.ConfigureBunkers(1)

	b := g.Bunkers()[0]
	b.Captured = true
	b.OwnerName = "Player-1"
	b.OwnerPlayerID = "human-1"

	var eastGate *BunkerSegment
	for _, seg := range b.Segments {
		if seg.Kind == BunkerSegGate && seg.MinX > b.Center.X {
			eastGate = seg
			break
		}
	}
	if eastGate == nil {
		t.Fatalf("expected east gate")
	}

	// Enemy near the gate must NOT open it
	enemy := g.New_catapult_at(0, 2)
	enemy.mu.Lock()
	enemy.name = "enemy-1"
	enemy.pos = ui.Vector{X: eastGate.MaxX + 4.0, Y: 0, Z: 0}
	enemy.mu.Unlock()
	g.updateBunkers()
	if eastGate.GateOpen {
		t.Fatalf("captured gate must NOT auto-open for an enemy")
	}

	// Owner approaching the gate MUST open it and allow passage without collision pushback
	owner := g.New_catapult_at(1, 2)
	owner.mu.Lock()
	owner.name = "Player-1"
	owner.playerID = "human-1"
	owner.life = 80
	owner.energy = 40
	owner.pos = ui.Vector{X: eastGate.MaxX + 4.0, Y: 0, Z: 0}
	owner.mu.Unlock()

	g.updateBunkers()
	if !eastGate.GateOpen || eastGate.GateOpenRatio <= 0 {
		t.Fatalf("captured gate should auto-open when owner approaches: open=%v ratio=%.2f", eastGate.GateOpen, eastGate.GateOpenRatio)
	}

	// Place owner right inside the gate doorway and confirm collision solver lets them pass through
	midGateX := (eastGate.MinX + eastGate.MaxX) * 0.5
	owner.mu.Lock()
	owner.pos = ui.Vector{X: midGateX, Y: 0, Z: 0}
	owner.mu.Unlock()
	g.resolveBunkerVehicleCollisions()
	owner.mu.RLock()
	gotX := owner.pos.X
	owner.mu.RUnlock()
	if math.Abs(gotX-midGateX) > 0.1 {
		t.Fatalf("open friendly gate should allow passage without pushback, got X=%.2f want %.2f", gotX, midGateX)
	}

	// Test bunker repair menu: walls, turrets, and core
	eastGate.Destroyed = true
	eastGate.HP = 0
	b.Turrets[0].Alive = false
	b.Turrets[0].HP = 0
	b.CoreSegment().HP = 100

	repairedWalls, _, err := g.RepairBunker(b.ID, "human-1", "walls")
	if err != nil || repairedWalls == 0 || eastGate.Destroyed || eastGate.HP != eastGate.MaxHP {
		t.Fatalf("RepairBunker(walls) failed: count=%d err=%v destroyed=%v hp=%d", repairedWalls, err, eastGate.Destroyed, eastGate.HP)
	}

	b.RepairCooldownRemain = 0
	repairedTurrets, _, err := g.RepairBunker(b.ID, "human-1", "turrets")
	if err != nil || repairedTurrets == 0 || !b.Turrets[0].Alive || b.Turrets[0].HP != b.Turrets[0].MaxHP {
		t.Fatalf("RepairBunker(turrets) failed: count=%d err=%v alive=%v hp=%d", repairedTurrets, err, b.Turrets[0].Alive, b.Turrets[0].HP)
	}

	b.RepairCooldownRemain = 0
	repairedCore, _, err := g.RepairBunker(b.ID, "human-1", "core")
	if err != nil || repairedCore == 0 || b.CoreSegment().HP != b.CoreSegment().MaxHP {
		t.Fatalf("RepairBunker(core) failed: count=%d err=%v coreHP=%d", repairedCore, err, b.CoreSegment().HP)
	}
	owner.mu.RLock()
	healedLife := owner.life
	owner.mu.RUnlock()
	if healedLife <= 80 {
		t.Fatalf("expected RepairBunker(core) to also heal owner tank, life=%d", healedLife)
	}
}

func TestEnemyTankRespawnsAtRemoteSecondaryPointAwayFromDeathAndBattlefield(t *testing.T) {
	g := NewGround()
	g.SetSeed(99)
	g.ConfigureEnvironment("hills", false)
	g.ConfigureBunkers(1)
	g.SetRespawnEnabled(true)

	// Human player fighting in the NE quadrant near the central bunker
	playerTank := g.New_catapult_at(0, 2)
	playerTank.SetController("human", "human-1")
	playerTank.mu.Lock()
	playerTank.name = "Player-1"
	playerTank.pos = ui.Vector{X: 70, Y: 55, Z: g.HeightAt(70, 55)}
	playerTank.mu.Unlock()

	// Enemy tank destroyed near the player in the active battlefield
	deathPos := ui.Vector{X: 90, Y: 65, Z: g.HeightAt(90, 65)}
	enemyTank := g.New_catapult_at(1, 2)
	enemyTank.SetController("ai", "")
	enemyTank.mu.Lock()
	enemyTank.name = "Enemy-1"
	enemyTank.pos = deathPos
	enemyTank.mu.Unlock()

	enemyTank.kill()
	for i := 0; i < RespawnDelayTicks; i++ {
		g.processRespawns()
	}

	if !enemyTank.IsAlive() {
		t.Fatalf("expected enemy tank to respawn after %d ticks", RespawnDelayTicks)
	}
	enemyTank.mu.RLock()
	respawnPos := enemyTank.pos
	enemyTank.mu.RUnlock()

	distFromDeath := math.Hypot(respawnPos.X-deathPos.X, respawnPos.Y-deathPos.Y)
	distFromPlayer := math.Hypot(respawnPos.X-70, respawnPos.Y-55)
	distFromCenter := math.Hypot(respawnPos.X, respawnPos.Y)

	if distFromDeath < g.halfSize*0.8 {
		t.Fatalf("expected enemy tank to respawn far from death spot (90,65), got (%.1f, %.1f) dist=%.1f",
			respawnPos.X, respawnPos.Y, distFromDeath)
	}
	if distFromPlayer < g.halfSize*0.8 {
		t.Fatalf("expected enemy tank to respawn far from alive player (70,55), got (%.1f, %.1f) dist=%.1f",
			respawnPos.X, respawnPos.Y, distFromPlayer)
	}
	if distFromCenter < g.halfSize*0.75 {
		t.Fatalf("expected enemy tank to respawn at outer secondary point away from battlefield center, got (%.1f, %.1f) r=%.1f",
			respawnPos.X, respawnPos.Y, distFromCenter)
	}
	if g.IsPointInsideAnyBunker(respawnPos.X, respawnPos.Y, 10.0) {
		t.Fatalf("respawn point (%.1f, %.1f) overlaps bunker", respawnPos.X, respawnPos.Y)
	}
	if g.terrain != nil && g.terrain.ObstacleAt(respawnPos.X, respawnPos.Y) != nil {
		t.Fatalf("respawn point (%.1f, %.1f) overlaps terrain obstacle", respawnPos.X, respawnPos.Y)
	}

	// Second kill right at the respawned outer outpost: must NOT respawn near that outpost again
	secondDeathPos := respawnPos
	enemyTank.kill()
	for i := 0; i < RespawnDelayTicks; i++ {
		g.processRespawns()
	}
	enemyTank.mu.RLock()
	secondRespawnPos := enemyTank.pos
	enemyTank.mu.RUnlock()

	distFromSecondDeath := math.Hypot(secondRespawnPos.X-secondDeathPos.X, secondRespawnPos.Y-secondDeathPos.Y)
	if distFromSecondDeath < g.halfSize*0.55 {
		t.Fatalf("expected enemy tank killed at outer outpost (%.1f, %.1f) to respawn at a different remote point, got (%.1f, %.1f) dist=%.1f",
			secondDeathPos.X, secondDeathPos.Y, secondRespawnPos.X, secondRespawnPos.Y, distFromSecondDeath)
	}
}
