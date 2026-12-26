package core

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"slingo/glog"
	"slingo/ui"
)

var (
	G_battle_ground = *NewGround()
)

// NewGround creates a fresh, isolated battle ground instance.
func NewGround() *Ground {
	return &Ground{
		name:                "ground",
		catapults:              make([]*Catapult, 0, GROUND_CAPACITY),
		balls:                  make([]*Ball, 0, GROUND_CAPACITY),
		energyPacks:            make([]*EnergyPack, 0, 16),
		ammoPacks:              make([]*AmmoPack, 0, 16),
		gravity:                Gravity,
		friction:               GroundFriction,
		air_drag:               AirDrag,
		energyRegen:            float64(EnergyRegenPerTick),
		repairEnabled:          true,
		repairEnergyPerLife:    RepairEnergyPerLife,
		energyPacksEnabled:     true,
		energyPackMax:          DefaultEnergyPackMax,
		energyPackAmount:       DefaultEnergyPackAmount,
		energyPackRespawnTicks: DefaultEnergyPackRespawnTicks,
		ammoPacksEnabled:       true,
		ammoPackMax:            DefaultAmmoPackMax,
		ammoPackRespawnTicks:   DefaultAmmoPackRespawnTicks,
		halfSize:               ArenaHalfSize,
		rng:                 rand.New(rand.NewSource(time.Now().UnixNano())),
		doneCh:              make(chan struct{}),
	}
}

func (self *Ground) SetSeed(seed int64) {
	self.rng = rand.New(rand.NewSource(seed))
}

func (self *Ground) ConfigureEnvironment(terrainMode string, windEnabled bool) {
	flat := terrainMode == "flat"
	self.terrain = NewTerrain(self.rng, self.halfSize, flat)
	self.windEnabled = windEnabled
	if windEnabled {
		self.windAngle = self.rng.Float64() * 360.0
		self.windSpeed = 1.5 + self.rng.Float64()*(MaxWindSpeed*0.5)
		rad := self.windAngle * math.Pi / 180.0
		self.wind = ui.Vector{
			X: self.windSpeed * math.Cos(rad),
			Y: self.windSpeed * math.Sin(rad),
			Z: 0,
		}
	} else {
		self.windSpeed = 0
		self.wind = ui.Vector{}
	}
}

// ConfigureRecovery configures per-tick energy regeneration and life repair rules.
// Setting energyRegen to 0 disables energy regeneration; setting repairEnabled to false disables repair.
func (self *Ground) ConfigureRecovery(energyRegen float64, repairEnabled bool, repairEnergyPerLife int) {
	if energyRegen < 0 {
		energyRegen = 0
	}
	if repairEnergyPerLife <= 0 {
		repairEnergyPerLife = RepairEnergyPerLife
	}
	self.energyRegen = energyRegen
	self.repairEnabled = repairEnabled
	self.repairEnergyPerLife = repairEnergyPerLife
}

// ConfigureEnergyPacks configures map-scattered energy packs and spawns the initial batch.
func (self *Ground) ConfigureEnergyPacks(enabled bool, initialCount, maxCount, amount, respawnTicks int) {
	self.energyPacks = self.energyPacks[:0]
	self.energyPacksEnabled = enabled
	if !enabled {
		return
	}
	if maxCount <= 0 {
		maxCount = DefaultEnergyPackMax
	}
	if amount <= 0 {
		amount = DefaultEnergyPackAmount
	}
	if respawnTicks < 0 {
		respawnTicks = 0
	}
	self.energyPackMax = maxCount
	self.energyPackAmount = amount
	self.energyPackRespawnTicks = respawnTicks

	if initialCount < 0 {
		initialCount = 0
	}
	if initialCount > maxCount {
		initialCount = maxCount
	}
	for i := 0; i < initialCount; i++ {
		self.spawnRandomEnergyPack()
	}
}

func (self *Ground) SpawnEnergyPack(pos ui.Vector, amount int) *EnergyPack {
	if amount <= 0 {
		amount = DefaultEnergyPackAmount
	}
	pos.Z = self.HeightAt(pos.X, pos.Y)
	self.nextPackID++
	pack := &EnergyPack{
		id:     self.nextPackID,
		pos:    pos,
		amount: amount,
		radius: EnergyPackRadius,
	}
	self.energyPacks = append(self.energyPacks, pack)
	return pack
}

func (self *Ground) spawnRandomEnergyPack() *EnergyPack {
	span := self.halfSize * 0.78
	var x, y float64
	for attempt := 0; attempt < 30; attempt++ {
		x = (self.rng.Float64()*2.0 - 1.0) * span
		y = (self.rng.Float64()*2.0 - 1.0) * span
		if self.IsPointInsideAnyBunker(x, y, 4.0) {
			continue
		}
		if ob := self.ObstacleAt(x, y); ob == nil || ob.Kind != ObstacleLava {
			break
		}
	}
	return self.SpawnEnergyPack(ui.Vector{X: x, Y: y}, self.energyPackAmount)
}

// ConfigureAmmoPacks configures map-scattered ammo packs and spawns the initial batch.
func (self *Ground) ConfigureAmmoPacks(enabled bool, initialCount, maxCount, respawnTicks int) {
	self.ammoPacks = self.ammoPacks[:0]
	self.ammoPacksEnabled = enabled
	if !enabled {
		return
	}
	if maxCount <= 0 {
		maxCount = DefaultAmmoPackMax
	}
	if respawnTicks < 0 {
		respawnTicks = 0
	}
	self.ammoPackMax = maxCount
	self.ammoPackRespawnTicks = respawnTicks

	if initialCount < 0 {
		initialCount = 0
	}
	if initialCount > maxCount {
		initialCount = maxCount
	}
	for i := 0; i < initialCount; i++ {
		self.spawnRandomAmmoPack()
	}
}

func (self *Ground) SpawnAmmoPack(pos ui.Vector) *AmmoPack {
	pos.Z = self.HeightAt(pos.X, pos.Y)
	self.nextAmmoPackID++
	pack := &AmmoPack{
		id:     self.nextAmmoPackID,
		pos:    pos,
		radius: AmmoPackRadius,
	}
	self.ammoPacks = append(self.ammoPacks, pack)
	return pack
}

func (self *Ground) spawnRandomAmmoPack() *AmmoPack {
	span := self.halfSize * 0.78
	var x, y float64
	for attempt := 0; attempt < 30; attempt++ {
		x = (self.rng.Float64()*2.0 - 1.0) * span
		y = (self.rng.Float64()*2.0 - 1.0) * span
		if self.IsPointInsideAnyBunker(x, y, 4.0) {
			continue
		}
		if ob := self.ObstacleAt(x, y); ob != nil && ob.Kind == ObstacleLava {
			continue
		}
		tooClose := false
		for _, ep := range self.energyPacks {
			if ep != nil && !ep.consumed && math.Hypot(x-ep.pos.X, y-ep.pos.Y) < 8.0 {
				tooClose = true
				break
			}
		}
		if !tooClose {
			for _, ap := range self.ammoPacks {
				if ap != nil && !ap.consumed && math.Hypot(x-ap.pos.X, y-ap.pos.Y) < 12.0 {
					tooClose = true
					break
				}
			}
		}
		if !tooClose {
			break
		}
	}
	return self.SpawnAmmoPack(ui.Vector{X: x, Y: y})
}

func (self *Ground) ObstacleAt(x, y float64) *TerrainObstacle {
	if self.terrain == nil {
		return nil
	}
	return self.terrain.ObstacleAt(x, y)
}

func (self *Ground) Terrain() *Terrain {
	return self.terrain
}

func (self *Ground) HeightAt(x, y float64) float64 {
	if self.terrain == nil {
		return 0
	}
	return self.terrain.HeightAt(x, y)
}

func (self *Ground) SlopeAt(x, y float64) (float64, float64) {
	if self.terrain == nil {
		return 0, 0
	}
	return self.terrain.SlopeAt(x, y)
}

func (self *Ground) FrictionAt(x, y float64) float64 {
	if self.terrain == nil {
		return self.friction
	}
	return self.terrain.FrictionAt(x, y)
}

func (self *Ground) Tick() int {
	return self.tick
}

func (self *Ground) NewBall(material ui.Material, pos ui.Vector, carried bool) *Ball {
	w, s, r := BallSpec(material)
	if !carried {
		pos.Z = self.HeightAt(pos.X, pos.Y)
	}
	self.nextBallID++
	ball := &Ball{
		id:         self.nextBallID,
		is_carried: carried,
		in_flight:  false,
		destroyed:  false,
		pos:        pos,
		prevPos:    pos,
		material:   material,
		weight:     w,
		size:       s,
		radius:     r,
	}
	self.balls = append(self.balls, ball)
	return ball
}

func (self *Ground) New_catapult() (cata *Catapult) {
	return self.New_catapult_at(len(self.catapults), 0)
}

// New_catapult_at spawns a catapult evenly spaced around a ring when total > 0.
func (self *Ground) New_catapult_at(idx, total int) (cata *Catapult) {
	spawnRadius := 65.0
	if len(self.bunkers) > 0 {
		spawnRadius = 118.0
	}
	if self.halfSize > 0 && spawnRadius > self.halfSize*0.62 {
		spawnRadius = self.halfSize * 0.62
	}
	var angle float64
	if total > 0 {
		angle = float64(idx) * (2.0 * math.Pi / float64(total))
	} else {
		spawnRadius = 50.0
		if len(self.bunkers) > 0 {
			spawnRadius = 110.0
		}
		angle = float64(idx) * math.Pi
		if idx >= 2 {
			angle = float64(idx) * (2.0 * math.Pi / 6.0)
		}
	}
	spawnX := spawnRadius * math.Cos(angle)
	spawnY := spawnRadius * math.Sin(angle)

	// Ensure catapults do not spawn inside a lava/water pool or inside any bunker
	for attempt := 0; attempt < 32; attempt++ {
		inPool := self.terrain != nil && self.terrain.ObstacleAt(spawnX, spawnY) != nil
		inBunker := self.IsPointInsideAnyBunker(spawnX, spawnY, 12.0)
		if !inPool && !inBunker {
			break
		}
		// Nudge outward along spawn angle or rotate slightly
		r := spawnRadius + float64((attempt/4)+1)*16.0
		a := angle + float64(attempt%4)*0.22
		if r > self.halfSize*0.84 {
			r = self.halfSize * 0.84
		}
		spawnX = r * math.Cos(a)
		spawnY = r * math.Sin(a)
	}

	spawnPos := ui.Vector{
		X: spawnX,
		Y: spawnY,
		Z: 0,
	}
	spawnPos.Z = self.HeightAt(spawnPos.X, spawnPos.Y)

	profile := DefaultVehicleCollisionProfile()
	cata = &Catapult{
		ground:           self,
		pos:              spawnPos,
		prevPos:          spawnPos,
		direction:        normalizeAngle((angle + math.Pi) * 180.0 / math.Pi),
		aim_direction:    normalizeAngle((angle + math.Pi) * 180.0 / math.Pi),
		aim_elevation:    45.0,
		command_chan:     make(chan ui.Command),
		instruction_chan: make(chan Instruction),
		done_chan:        make(chan struct{}),
		balls:            make([]*Ball, 0, CARTRIDGE_CAPACITY),
		life:             DefaultLife,
		max_life:         DefaultMaxLife,
		energy:           DefaultEnergy,
		alive:            true,
		weight:           DefaultWeight,
		radius:           profile.MoveRadius,
		collisionProfile: profile,
		capacity_energy:  DefaultCapacityEnergy,
		capacity_weight:  DefaultCapacityWeight,
		capacity_size:    DefaultCapacitySize,
	}

	for i := 0; i < InitialStoneCount; i++ {
		cata.balls = append(cata.balls, self.NewBall(ui.Stone, spawnPos, true))
	}
	for i := 0; i < InitialPlumbumCount; i++ {
		cata.balls = append(cata.balls, self.NewBall(ui.Plumbum, spawnPos, true))
	}

	go cata.interprete()

	self.cataMu.Lock()
	self.catapults = append(self.catapults, cata)
	totalCount := len(self.catapults)
	self.cataMu.Unlock()
	glog.Infof("catapult #%d spawned at (%.1f, %.1f), total=%d", idx, spawnPos.X, spawnPos.Y, totalCount)
	return cata
}

func (self *Ground) Start_all_catapults() {
	for _, cata := range self.catapults {
		cata.name = cata.Bot.GetName()
		glog.Infof("bot(%s) start.", cata.name)
		go cata.Bot.Start(cata.command_chan)
	}
}

func (self *Ground) Stop_all_catapults() {
	self.stopOnce.Do(func() {
		if self.doneCh != nil {
			close(self.doneCh)
		}
	})
	self.spawnMu.Lock()
	for _, req := range self.pendingSpawns {
		if req.resultCh != nil {
			close(req.resultCh)
		}
	}
	self.pendingSpawns = nil
	self.pendingRetires = nil
	self.spawnMu.Unlock()

	for _, cata := range self.catapults {
		if cata != nil {
			cata.stopGoroutines()
		}
	}
}

// EnqueueSpawn queues a new catapult to be spawned on the simulation goroutine at the next tick.
func (self *Ground) EnqueueSpawn(ctx context.Context, bot ui.AI, controller, playerID string, pos *ui.Vector) (*Catapult, error) {
	if bot == nil {
		return nil, fmt.Errorf("bot is nil")
	}
	resCh := make(chan *Catapult, 1)
	var posCopy *ui.Vector
	if pos != nil {
		p := *pos
		posCopy = &p
	}

	self.spawnMu.Lock()
	select {
	case <-self.doneCh:
		self.spawnMu.Unlock()
		return nil, fmt.Errorf("match already stopped")
	default:
	}
	self.pendingSpawns = append(self.pendingSpawns, spawnRequest{
		bot:        bot,
		controller: controller,
		playerID:   playerID,
		pos:        posCopy,
		resultCh:   resCh,
	})
	self.spawnMu.Unlock()

	select {
	case cata, ok := <-resCh:
		if !ok || cata == nil {
			return nil, fmt.Errorf("match stopped before spawn completed")
		}
		return cata, nil
	case <-self.doneCh:
		return nil, fmt.Errorf("match stopped")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// EnqueueAlliedSpawn queues an allied AI catapult to be deployed from a captured bunker.
func (self *Ground) EnqueueAlliedSpawn(ctx context.Context, bot ui.AI, ownerName, ownerPlayerID string, bunkerID int) (*Catapult, error) {
	if bot == nil {
		return nil, fmt.Errorf("bot is nil")
	}
	bunker := self.BunkerByID(bunkerID)
	if bunker == nil || bunker.Destroyed || !bunker.Captured {
		return nil, fmt.Errorf("bunker %d is not captured", bunkerID)
	}
	pos, facing := self.ChooseBunkerDeployPos(bunker)
	bunker.DeployCooldownRemain = BunkerDeployCooldownTicks

	resCh := make(chan *Catapult, 1)
	posCopy := pos
	facingCopy := facing

	self.spawnMu.Lock()
	select {
	case <-self.doneCh:
		self.spawnMu.Unlock()
		return nil, fmt.Errorf("match already stopped")
	default:
	}
	self.pendingSpawns = append(self.pendingSpawns, spawnRequest{
		bot:           bot,
		controller:    "ai",
		ownerName:     ownerName,
		ownerPlayerID: ownerPlayerID,
		fromBunkerID:  bunkerID,
		pos:           &posCopy,
		facing:        &facingCopy,
		resultCh:      resCh,
	})
	self.spawnMu.Unlock()

	select {
	case cata, ok := <-resCh:
		if !ok || cata == nil {
			return nil, fmt.Errorf("match stopped before spawn completed")
		}
		self.recordEvent(FrameEvent{
			Type:      "bunker_deploy",
			Actor:     ownerName,
			Target:    bot.GetName(),
			Pos:       toVec3(posCopy),
			Direction: facingCopy,
			Detail:    bunker.Name,
		})
		return cata, nil
	case <-self.doneCh:
		return nil, fmt.Errorf("match stopped")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// PlayerPosition returns the current position and alive status of a human player's catapult.
func (self *Ground) PlayerPosition(playerID string) (ui.Vector, string, bool) {
	if playerID == "" {
		return ui.Vector{}, "", false
	}
	self.cataMu.RLock()
	catas := make([]*Catapult, len(self.catapults))
	copy(catas, self.catapults)
	self.cataMu.RUnlock()

	for _, c := range catas {
		if c == nil {
			continue
		}
		c.mu.RLock()
		match := c.playerID == playerID && c.alive && c.life > 0
		pos := c.pos
		name := c.name
		c.mu.RUnlock()
		if match {
			return pos, name, true
		}
	}
	return ui.Vector{}, "", false
}

// EnqueueRetirePlayer queues an active human-controlled catapult to be retired on the simulation goroutine.
func (self *Ground) EnqueueRetirePlayer(playerID string) bool {
	if playerID == "" {
		return false
	}
	self.spawnMu.Lock()
	defer self.spawnMu.Unlock()
	select {
	case <-self.doneCh:
		return false
	default:
	}
	self.pendingRetires = append(self.pendingRetires, playerID)
	return true
}

// CatapultNames returns the names of all catapults currently registered on this ground.
func (self *Ground) CatapultNames() []string {
	self.cataMu.RLock()
	defer self.cataMu.RUnlock()
	names := make([]string, 0, len(self.catapults))
	for _, c := range self.catapults {
		if c == nil {
			continue
		}
		c.mu.RLock()
		n := c.name
		c.mu.RUnlock()
		if n != "" {
			names = append(names, n)
		}
	}
	return names
}

// SetRespawnEnabled toggles automatic vehicle respawn after destruction.
func (self *Ground) SetRespawnEnabled(enabled bool) {
	self.respawnEnabled = enabled
}

// RespawnEnabled reports whether destroyed vehicles automatically respawn.
func (self *Ground) RespawnEnabled() bool {
	return self.respawnEnabled
}

// processRespawns decrements respawn timers for dead non-retired vehicles and revives them at a safe location.
func (self *Ground) processRespawns() {
	if !self.respawnEnabled {
		return
	}
	for _, cata := range self.catapults {
		if cata == nil {
			continue
		}
		cata.mu.Lock()
		if cata.alive || cata.retired {
			cata.mu.Unlock()
			continue
		}
		if cata.respawnTicks > 1 {
			cata.respawnTicks--
			cata.mu.Unlock()
			continue
		}
		// Revive this catapult!
		fromBunkerID := cata.fromBunkerID
		deathPos := cata.pos
		cata.mu.Unlock()

		var spawnPos ui.Vector
		var facing float64
		var respawnPointName string
		if fromBunkerID > 0 {
			if b := self.BunkerByID(fromBunkerID); b != nil && !b.Destroyed && b.IsAlliedWith(cata) {
				spawnPos, facing = self.ChooseBunkerDeployPos(b)
				respawnPointName = b.Name
			} else {
				spawnPos, respawnPointName = self.chooseRemoteRespawnPos(deathPos, cata)
				facing = normalizeAngle(math.Atan2(-spawnPos.Y, -spawnPos.X) * 180.0 / math.Pi)
			}
		} else {
			spawnPos, respawnPointName = self.chooseRemoteRespawnPos(deathPos, cata)
			facing = normalizeAngle(math.Atan2(-spawnPos.Y, -spawnPos.X) * 180.0 / math.Pi)
		}

		// Replenish initial ammo pack
		newBalls := make([]*Ball, 0, InitialStoneCount+InitialPlumbumCount)
		for i := 0; i < InitialStoneCount; i++ {
			newBalls = append(newBalls, self.NewBall(ui.Stone, spawnPos, true))
		}
		for i := 0; i < InitialPlumbumCount; i++ {
			newBalls = append(newBalls, self.NewBall(ui.Plumbum, spawnPos, true))
		}

		cata.mu.Lock()
		if cata.retired {
			cata.mu.Unlock()
			continue
		}
		cata.alive = true
		cata.life = cata.max_life
		cata.energy = cata.capacity_energy
		cata.respawnTicks = 0
		cata.respawns++
		cata.pos = spawnPos
		cata.prevPos = spawnPos
		cata.direction = facing
		cata.aim_direction = facing
		cata.aim_elevation = 35.0
		cata.left_wheel_force = 0
		cata.right_wheel_force = 0
		cata.left_speed_scalar = 0
		cata.right_speed_scalar = 0
		cata.left_wheel_speed = ui.Vector{}
		cata.right_wheel_speed = ui.Vector{}
		cata.load_slot = nil
		cata.balls = newBalls
		name := cata.name
		deaths := cata.deaths
		respawns := cata.respawns
		cata.mu.Unlock()

		detail := fmt.Sprintf("deaths=%d respawns=%d", deaths, respawns)
		if respawnPointName != "" {
			detail = fmt.Sprintf("point=%s %s", respawnPointName, detail)
		}
		glog.Infof("[tick %d] RESPAWN! %s revived at %s (%.1f, %.1f) (deaths=%d, respawns=%d)",
			self.tick, name, respawnPointName, spawnPos.X, spawnPos.Y, deaths, respawns)
		self.recordEvent(FrameEvent{
			Type:   "respawn",
			Actor:  name,
			Pos:    toVec3(spawnPos),
			Detail: detail,
		})
	}
}

// IsPlayerAlive reports whether a catapult bound to playerID exists on this ground and is alive (or pending respawn).
func (self *Ground) IsPlayerAlive(playerID string) bool {
	if playerID == "" {
		return false
	}
	self.cataMu.RLock()
	catas := make([]*Catapult, len(self.catapults))
	copy(catas, self.catapults)
	self.cataMu.RUnlock()

	for _, c := range catas {
		if c == nil {
			continue
		}
		c.mu.RLock()
		match := c.playerID == playerID && !c.retired && ((c.alive && c.life > 0) || (self.respawnEnabled && c.respawnTicks > 0))
		c.mu.RUnlock()
		if match {
			return true
		}
	}
	return false
}

// ProcessPendingSpawns instantiates queued catapults and retires departed players on the simulation goroutine.
func (self *Ground) ProcessPendingSpawns() {
	self.spawnMu.Lock()
	var reqs []spawnRequest
	if len(self.pendingSpawns) > 0 {
		reqs = make([]spawnRequest, len(self.pendingSpawns))
		copy(reqs, self.pendingSpawns)
		self.pendingSpawns = self.pendingSpawns[:0]
	}
	var retires []string
	if len(self.pendingRetires) > 0 {
		retires = make([]string, len(self.pendingRetires))
		copy(retires, self.pendingRetires)
		self.pendingRetires = self.pendingRetires[:0]
	}
	self.spawnMu.Unlock()

	if len(retires) > 0 {
		retireSet := make(map[string]struct{}, len(retires))
		for _, id := range retires {
			retireSet[id] = struct{}{}
		}
		for _, c := range self.catapults {
			if c == nil {
				continue
			}
			c.mu.RLock()
			pid := c.playerID
			alive := c.alive
			pendingRespawn := c.respawnTicks > 0
			c.mu.RUnlock()
			if (alive || pendingRespawn) && pid != "" {
				if _, ok := retireSet[pid]; ok {
					c.mu.Lock()
					c.retired = true
					c.respawnTicks = 0
					c.mu.Unlock()
					if alive {
						c.kill()
					} else {
						c.stopGoroutines()
					}
				}
			}
		}
	}

	for _, req := range reqs {
		cata := self.spawnDynamicCatapult(req)
		if req.resultCh != nil {
			req.resultCh <- cata
		}
	}
}

type secondaryRespawnPoint struct {
	name string
	pos  ui.Vector
}

// secondaryRespawnPoints returns outer-perimeter secondary respawn points located far from the
// central battlefield, each validated to be clear of bunkers and terrain hazard pools.
func (self *Ground) secondaryRespawnPoints() []secondaryRespawnPoint {
	half := self.halfSize
	if half <= 0 {
		half = ArenaHalfSize
	}
	corner := half * 0.84
	edge := half * 0.88
	maxCoord := half - 12.0
	if maxCoord < 10.0 {
		maxCoord = half * 0.9
	}

	raw := []secondaryRespawnPoint{
		{name: "NW-Outpost", pos: ui.Vector{X: -corner, Y: corner}},
		{name: "NE-Outpost", pos: ui.Vector{X: corner, Y: corner}},
		{name: "SE-Outpost", pos: ui.Vector{X: corner, Y: -corner}},
		{name: "SW-Outpost", pos: ui.Vector{X: -corner, Y: -corner}},
		{name: "N-Outpost", pos: ui.Vector{X: 0, Y: edge}},
		{name: "E-Outpost", pos: ui.Vector{X: edge, Y: 0}},
		{name: "S-Outpost", pos: ui.Vector{X: 0, Y: -edge}},
		{name: "W-Outpost", pos: ui.Vector{X: -edge, Y: 0}},
	}

	isClear := func(x, y float64) bool {
		if self.IsPointInsideAnyBunker(x, y, 12.0) {
			return false
		}
		if self.terrain != nil && self.terrain.ObstacleAt(x, y) != nil {
			return false
		}
		return true
	}

	out := make([]secondaryRespawnPoint, 0, len(raw))
	for _, pt := range raw {
		x := clampFloat(pt.pos.X, -maxCoord, maxCoord)
		y := clampFloat(pt.pos.Y, -maxCoord, maxCoord)
		if !isClear(x, y) {
			found := false
			for ring := 1; ring <= 3 && !found; ring++ {
				dist := float64(ring) * 12.0
				for k := 0; k < 8; k++ {
					ang := float64(k) * (math.Pi / 4.0)
					cx := clampFloat(x+dist*math.Cos(ang), -maxCoord, maxCoord)
					cy := clampFloat(y+dist*math.Sin(ang), -maxCoord, maxCoord)
					if isClear(cx, cy) {
						x, y = cx, cy
						found = true
						break
					}
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, secondaryRespawnPoint{
			name: pt.name,
			pos:  ui.Vector{X: x, Y: y, Z: self.HeightAt(x, y)},
		})
	}
	return out
}

// chooseRemoteRespawnPos selects a secondary outer-perimeter respawn point far from both
// the vehicle's death location and the active battlefield (alive enemies and bunkers).
func (self *Ground) chooseRemoteRespawnPos(deathPos ui.Vector, selfCata *Catapult) (ui.Vector, string) {
	points := self.secondaryRespawnPoints()
	if len(points) == 0 {
		return self.chooseSafeSpawnPos(), ""
	}

	selfFaction := ""
	if selfCata != nil {
		selfFaction = selfCata.FactionKey()
	}

	// Compute active battlefield centroid from alive vehicles and intact bunkers
	bfX, bfY := 0.0, 0.0
	bfWeight := 0.0
	for _, b := range self.bunkers {
		if b == nil || b.Destroyed {
			continue
		}
		bfX += b.Center.X
		bfY += b.Center.Y
		bfWeight += 1.0
	}

	type aliveInfo struct {
		pos       ui.Vector
		isHostile bool
	}
	aliveVehicles := make([]aliveInfo, 0, len(self.catapults))
	for _, c := range self.catapults {
		if c == nil || c == selfCata || !c.IsAlive() {
			continue
		}
		c.mu.RLock()
		cPos := c.pos
		cFaction := c.factionKeyLocked()
		c.mu.RUnlock()
		hostile := selfFaction == "" || cFaction != selfFaction
		aliveVehicles = append(aliveVehicles, aliveInfo{pos: cPos, isHostile: hostile})
		w := 1.0
		if hostile {
			w = 1.5
		}
		bfX += cPos.X * w
		bfY += cPos.Y * w
		bfWeight += w
	}
	if bfWeight > 0 {
		bfX /= bfWeight
		bfY /= bfWeight
	}

	half := self.halfSize
	if half <= 0 {
		half = ArenaHalfSize
	}
	minDeathDist := math.Max(120.0, half*0.55)

	bestIdx := 0
	bestScore := math.Inf(-1)
	for i, pt := range points {
		deathDist := math.Hypot(pt.pos.X-deathPos.X, pt.pos.Y-deathPos.Y)
		battlefieldDist := math.Hypot(pt.pos.X-bfX, pt.pos.Y-bfY)
		originDist := math.Hypot(pt.pos.X, pt.pos.Y)

		minEnemyDist := math.Inf(1)
		minAnyAliveDist := math.Inf(1)
		for _, av := range aliveVehicles {
			d := math.Hypot(pt.pos.X-av.pos.X, pt.pos.Y-av.pos.Y)
			if d < minAnyAliveDist {
				minAnyAliveDist = d
			}
			if av.isHostile && d < minEnemyDist {
				minEnemyDist = d
			}
		}
		if math.IsInf(minEnemyDist, 1) {
			minEnemyDist = battlefieldDist
		}

		score := minEnemyDist*1.4 + deathDist*1.0 + battlefieldDist*0.6 + originDist*0.25
		if deathDist < minDeathDist {
			score -= 500.0
		}
		if minAnyAliveDist < 25.0 {
			score -= 400.0
		}
		// Small tie-breaking jitter so equally remote outposts vary naturally
		if self.rng != nil {
			score += self.rng.Float64() * 12.0
		}

		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}

	chosen := points[bestIdx]
	finalPos := chosen.pos

	// Apply a small safe offset around the outpost so simultaneous respawns don't stack on top of each other
	maxCoord := half - 10.0
	for attempt := 0; attempt < 8; attempt++ {
		tooClose := false
		for _, av := range aliveVehicles {
			if math.Hypot(finalPos.X-av.pos.X, finalPos.Y-av.pos.Y) < CatapultRadius*3.0 {
				tooClose = true
				break
			}
		}
		if !tooClose {
			break
		}
		ang := float64(attempt) * (math.Pi / 4.0)
		if self.rng != nil {
			ang += self.rng.Float64() * 0.4
		}
		cx := clampFloat(chosen.pos.X+10.0*math.Cos(ang), -maxCoord, maxCoord)
		cy := clampFloat(chosen.pos.Y+10.0*math.Sin(ang), -maxCoord, maxCoord)
		if !self.IsPointInsideAnyBunker(cx, cy, 10.0) && (self.terrain == nil || self.terrain.ObstacleAt(cx, cy) == nil) {
			finalPos = ui.Vector{X: cx, Y: cy, Z: self.HeightAt(cx, cy)}
		}
	}

	finalPos.Z = self.HeightAt(finalPos.X, finalPos.Y)
	return finalPos, chosen.name
}

func (self *Ground) chooseSafeSpawnPos() ui.Vector {
	// Try candidate points around a ring and pick the one farthest from existing alive catapults
	bestPos := ui.Vector{X: 110, Y: 0}
	bestMinDist := -1.0
	for i := 0; i < 32; i++ {
		angle := self.rng.Float64() * 2.0 * math.Pi
		r := 25.0 + self.rng.Float64()*45.0
		if len(self.bunkers) > 0 {
			r = 85.0 + self.rng.Float64()*75.0
		}
		cand := ui.Vector{
			X: clampFloat(r*math.Cos(angle), -self.halfSize*0.8, self.halfSize*0.8),
			Y: clampFloat(r*math.Sin(angle), -self.halfSize*0.8, self.halfSize*0.8),
		}
		if self.IsPointInsideAnyBunker(cand.X, cand.Y, 10.0) {
			continue
		}
		if self.terrain != nil && self.terrain.ObstacleAt(cand.X, cand.Y) != nil {
			continue
		}
		minDist := 1e9
		for _, c := range self.catapults {
			if c == nil || !c.IsAlive() {
				continue
			}
			c.mu.RLock()
			d := math.Hypot(cand.X-c.pos.X, cand.Y-c.pos.Y)
			c.mu.RUnlock()
			if d < minDist {
				minDist = d
			}
		}
		if minDist > bestMinDist {
			bestMinDist = minDist
			bestPos = cand
		}
	}
	bestPos.Z = self.HeightAt(bestPos.X, bestPos.Y)
	return bestPos
}

func (self *Ground) spawnDynamicCatapult(req spawnRequest) *Catapult {
	bot := req.bot
	bot.Init()
	var spawnPos ui.Vector
	if req.pos != nil {
		x := clampFloat(req.pos.X, -self.halfSize*0.9, self.halfSize*0.9)
		y := clampFloat(req.pos.Y, -self.halfSize*0.9, self.halfSize*0.9)
		spawnPos = ui.Vector{X: x, Y: y, Z: self.HeightAt(x, y)}
	} else {
		spawnPos = self.chooseSafeSpawnPos()
	}

	facing := normalizeAngle(math.Atan2(-spawnPos.Y, -spawnPos.X) * 180.0 / math.Pi)
	if req.facing != nil {
		facing = normalizeAngle(*req.facing)
	}
	profile := DefaultVehicleCollisionProfile()
	cata := &Catapult{
		ground:           self,
		name:             bot.GetName(),
		controller:       req.controller,
		playerID:         req.playerID,
		ownerName:        req.ownerName,
		ownerPlayerID:    req.ownerPlayerID,
		fromBunkerID:     req.fromBunkerID,
		pos:              spawnPos,
		prevPos:          spawnPos,
		direction:        facing,
		aim_direction:    facing,
		aim_elevation:    45.0,
		turretLocked:     false,
		command_chan:     make(chan ui.Command),
		instruction_chan: make(chan Instruction),
		done_chan:        make(chan struct{}),
		balls:            make([]*Ball, 0, CARTRIDGE_CAPACITY),
		life:             DefaultLife,
		max_life:         DefaultMaxLife,
		energy:           DefaultEnergy,
		alive:            true,
		Bot:              bot,
		weight:           DefaultWeight,
		radius:           profile.MoveRadius,
		collisionProfile: profile,
		capacity_energy:  DefaultCapacityEnergy,
		capacity_weight:  DefaultCapacityWeight,
		capacity_size:    DefaultCapacitySize,
	}

	for i := 0; i < InitialStoneCount; i++ {
		cata.balls = append(cata.balls, self.NewBall(ui.Stone, spawnPos, true))
	}
	for i := 0; i < InitialPlumbumCount; i++ {
		cata.balls = append(cata.balls, self.NewBall(ui.Plumbum, spawnPos, true))
	}

	go cata.interprete()
	go bot.Start(cata.command_chan)

	self.cataMu.Lock()
	self.catapults = append(self.catapults, cata)
	total := len(self.catapults)
	self.cataMu.Unlock()
	glog.Infof("dynamic catapult(%s, controller=%s, player_id=%s, owner=%s) spawned at (%.1f, %.1f), total=%d",
		cata.name, req.controller, req.playerID, req.ownerName, spawnPos.X, spawnPos.Y, total)
	return cata
}

// SetPlayerTurretLocked toggles turret-to-heading lock for a human-controlled catapult.
func (self *Ground) SetPlayerTurretLocked(playerID string, locked bool) bool {
	if playerID == "" {
		return false
	}
	self.cataMu.RLock()
	catas := make([]*Catapult, len(self.catapults))
	copy(catas, self.catapults)
	self.cataMu.RUnlock()

	for _, c := range catas {
		if c == nil {
			continue
		}
		c.mu.RLock()
		match := c.playerID == playerID
		c.mu.RUnlock()
		if match {
			c.SetTurretLocked(locked)
			return true
		}
	}
	return false
}

// Step_all_catapults executes at most one instruction per alive catapult in randomized order.
func (self *Ground) Step_all_catapults() {
	n := len(self.catapults)
	if n == 0 {
		return
	}
	order := self.rng.Perm(n)
	timeout := time.Duration(StepWaitTimeoutMs) * time.Millisecond

	for _, idx := range order {
		cata := self.catapults[idx]
		if cata == nil || !cata.IsAlive() {
			continue
		}
		select {
		case instruction := <-cata.instruction_chan:
			cata.execute(instruction)
		case <-time.After(timeout):
			// Bot has no instruction ready for this tick
		}
	}
}

func (self *Ground) scan(scanner *Catapult, origin ui.Vector, direction float64, scope float64, distance float64) ([]*Ball, []*Catapult, []*EnergyPack, []*AmmoPack, []*ui.BunkerTarget) {
	if distance <= 0 || scope <= 0 {
		return nil, nil, nil, nil, nil
	}
	halfScope := scope / 2.0
	if halfScope > 180.0 {
		halfScope = 180.0
	}
	dir := normalizeAngle(direction)

	inSector := func(target ui.Vector) bool {
		dx := target.X - origin.X
		dy := target.Y - origin.Y
		dz := target.Z - origin.Z
		d := math.Sqrt(dx*dx + dy*dy + dz*dz)
		if d > distance {
			return false
		}
		if d < 1e-6 {
			return true
		}
		bearing := normalizeAngle(math.Atan2(dy, dx) * 180.0 / math.Pi)
		return shortestAngleDiff(dir, bearing) <= halfScope
	}

	foundBalls := make([]*Ball, 0)
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed || ball.is_carried {
			continue
		}
		if inSector(ball.pos) {
			foundBalls = append(foundBalls, ball)
		}
	}

	foundCatas := make([]*Catapult, 0)
	for _, cata := range self.catapults {
		if cata == nil || cata == scanner || !cata.IsAlive() {
			continue
		}
		// Never report allied vehicles as hostile targets to AI scanners
		if scanner != nil && sameFaction(scanner, cata) {
			continue
		}
		cata.mu.RLock()
		pos := cata.pos
		cata.mu.RUnlock()
		if inSector(pos) {
			foundCatas = append(foundCatas, cata)
		}
	}

	foundPacks := make([]*EnergyPack, 0)
	for _, pack := range self.energyPacks {
		if pack == nil || pack.consumed {
			continue
		}
		if inSector(pack.pos) {
			foundPacks = append(foundPacks, pack)
		}
	}

	foundAmmoPacks := make([]*AmmoPack, 0)
	for _, pack := range self.ammoPacks {
		if pack == nil || pack.consumed {
			continue
		}
		if inSector(pack.pos) {
			foundAmmoPacks = append(foundAmmoPacks, pack)
		}
	}

	foundBunkers := make([]*ui.BunkerTarget, 0)
	for _, b := range self.bunkers {
		if b == nil || b.Destroyed {
			continue
		}
		// Never report a bunker owned by the scanner's own faction as a hostile target
		if scanner != nil && b.IsAlliedWith(scanner) {
			continue
		}
		for _, seg := range b.Segments {
			if seg == nil || seg.Destroyed {
				continue
			}
			if seg.Kind != BunkerSegGate && seg.Kind != BunkerSegCore {
				continue
			}
			c := seg.Center()
			if inSector(c) {
				foundBunkers = append(foundBunkers, &ui.BunkerTarget{
					BunkerID: b.ID,
					Kind:     string(seg.Kind),
					Pos:      c,
					HP:       seg.HP,
					MaxHP:    seg.MaxHP,
				})
			}
		}
		for _, t := range b.Turrets {
			if t == nil || !t.Alive {
				continue
			}
			if inSector(t.Pos) {
				foundBunkers = append(foundBunkers, &ui.BunkerTarget{
					BunkerID: b.ID,
					Kind:     "turret",
					Pos:      t.Pos,
					HP:       t.HP,
					MaxHP:    t.MaxHP,
				})
			}
		}
	}

	return foundBalls, foundCatas, foundPacks, foundAmmoPacks, foundBunkers
}

func (self *Ground) AliveCatapults() []*Catapult {
	alive := make([]*Catapult, 0, len(self.catapults))
	for _, cata := range self.catapults {
		if cata != nil && cata.IsAlive() {
			alive = append(alive, cata)
		}
	}
	return alive
}

// ActiveHostileBunkers returns the number of active bunkers that are not owned by factionKey.
// If factionKey is empty, counts all non-destroyed bunkers.
func (self *Ground) ActiveHostileBunkers(factionKey string) int {
	count := 0
	for _, b := range self.bunkers {
		if b == nil || b.Destroyed {
			continue
		}
		if factionKey != "" && b.Captured && b.FactionKey() == factionKey {
			continue
		}
		count++
	}
	return count
}

func (self *Ground) ActiveBunkers() int {
	return self.ActiveHostileBunkers("")
}

// WinnerName returns the winning player/commander name when the match is over, or "" for a draw.
func (self *Ground) WinnerName() string {
	alive := self.AliveCatapults()
	if len(alive) == 0 {
		return ""
	}
	firstKey := alive[0].FactionKey()
	winnerName, _ := alive[0].OwnerIdentity()
	for _, c := range alive[1:] {
		if c.FactionKey() != firstKey {
			return ""
		}
	}
	return winnerName
}

func (self *Ground) IsGameOver() bool {
	// When automatic respawn is enabled, the battle runs continuously until max_ticks or manual stop.
	if self.respawnEnabled {
		return false
	}
	alive := self.AliveCatapults()
	if len(alive) == 0 {
		return true
	}
	firstKey := alive[0].FactionKey()
	for _, c := range alive[1:] {
		if c.FactionKey() != firstKey {
			// Multiple opposing factions are still alive
			return false
		}
	}
	// Only one faction survives: match continues if any bunker is still hostile to this faction
	if self.ActiveHostileBunkers(firstKey) > 0 {
		return false
	}
	if len(self.catapults) <= 1 {
		return len(self.bunkers) > 0
	}
	return true
}

func (self *Ground) Summary() string {
	var b strings.Builder
	alive := self.AliveCatapults()
	winner := self.WinnerName()
	if winner != "" {
		fmt.Fprintf(&b, "Winner: %s (tick=%d)\n", winner, self.tick)
	} else if len(alive) == 0 {
		fmt.Fprintf(&b, "Draw: all catapults destroyed (tick=%d)\n", self.tick)
	} else {
		fmt.Fprintf(&b, "Draw / Max ticks reached (tick=%d, alive=%d)\n", self.tick, len(alive))
	}
	for _, cata := range self.catapults {
		cata.mu.RLock()
		fmt.Fprintf(&b, "  - %s: alive=%v life=%d/%d energy=%d/%d pos=(%.1f,%.1f) ammo=%d loaded=%v\n",
			cata.name, cata.alive, cata.life, cata.max_life, cata.energy, cata.capacity_energy,
			cata.pos.X, cata.pos.Y, len(cata.balls), cata.load_slot != nil)
		cata.mu.RUnlock()
	}
	return b.String()
}
