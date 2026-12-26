package core

import "slingo/ui"

const (
	GROUND_CAPACITY    int = 100
	CARTRIDGE_CAPACITY int = 100
)

// Physics & arena defaults
const (
	TickDT            float64 = 0.1   // seconds per simulation tick
	Gravity           float64 = 9.8   // m/s^2
	GroundFriction          float64 = 0.80 // baseline ground rolling friction coefficient
	AngularFrictionScale    float64 = 4.5  // lateral track scrubbing multiplier for differential steering
	DrivetrainBrakeFriction float64 = 0.75 // extra motor/drivetrain braking when coasting or reverse-braking
	AirDrag           float64 = 0.02  // aerodynamic drag coefficient
	ArenaHalfSize     float64 = 520.0 // arena spans [-ArenaHalfSize, ArenaHalfSize] (1040m x 1040m, 4x area)
	TerrainGridSize   int     = 101   // terrain snapshot sample resolution (101x101)
	MaxWindSpeed      float64 = 8.0   // max horizontal wind speed (m/s)
	WindChangeRate    float64 = 0.25  // per-tick wind speed drift amplitude
	SlopeGravityScale float64 = 0.25  // gravity scale along terrain slope (felt on hills without stalling)
)

// Catapult defaults
const (
	DefaultLife           int     = 150
	DefaultMaxLife        int     = 150
	DefaultEnergy         int     = 120
	DefaultCapacityEnergy int     = 120
	EnergyRegenPerTick    float64 = 0.25
	DefaultWeight         int     = 200
	DefaultCapacityWeight int     = 375
	DefaultCapacitySize   int     = 250
	CatapultRadius        float64 = 3.0
	WheelBase             float64 = 2.0
	PickUpRadius          float64 = 5.0
	MuzzleHeight          float64 = 1.0
	MaxWheelForce         float64 = 200.0
	WheelThrustScale      float64 = 10.2 // propulsion multiplier balanced with GroundFriction for brisk, fast-paced movement
	WheelTurnScale        float64 = 7.5  // differential steering responsiveness balanced with AngularFrictionScale
	MaxFireSpeed          float64 = 75.0
)

// Vehicle-to-vehicle collision parameters
const (
	VehicleCollisionRestitution float64 = 0.25 // inelastic-leaning bump feel for heavy vehicles
	VehicleCollisionSpinScale   float64 = 0.22 // angular deflection from off-center glancing impacts
	RamDamageMinSpeed           float64 = 8.0  // minimum closing speed (m/s) to inflict ramming damage
	RamDamageScale              float64 = 1.4  // damage per m/s above RamDamageMinSpeed (mass-weighted)
	RamDamageMax                int     = 30   // cap per single ramming impact
)

// Ball material properties (stone vs plumbum)
const (
	StoneWeight   int     = 10
	StoneSize     int     = 10
	StoneRadius   float64 = 0.5
	PlumbumWeight int     = 25
	PlumbumSize   int     = 6
	PlumbumRadius float64 = 0.4
)

// Projectile ground impact, bounce, and rolling physics
const (
	BallBounceRestitutionStone           float64 = 0.15 // low dirt-impact bounce for rough stone
	BallBounceRestitutionPlumbum         float64 = 0.20 // slightly higher bounce for dense lead/iron ball
	BallImpactTangentialRetentionStone   float64 = 0.44 // horizontal speed kept on dirt impact (stone)
	BallImpactTangentialRetentionPlumbum float64 = 0.52 // horizontal speed kept on dirt impact (plumbum)
	BallLiquidImpactRetention            float64 = 0.22 // heavy splash damping when landing in water/lava
	BallMinBounceSpeed                   float64 = 3.5  // minimum post-impact normal speed (m/s) to hop
	BallMaxBounces                       int     = 2    // maximum ground hops before settling into roll
	BallRollFrictionStone                float64 = 0.36 // rolling resistance coefficient on baseline terrain (stone)
	BallRollFrictionPlumbum              float64 = 0.24 // rolling resistance coefficient on baseline terrain (plumbum)
	BallRollViscousDrag                  float64 = 0.25 // gentle turf/grass drag proportional to rolling speed
	BallRollLiquidDrag                   float64 = 2.5  // extra viscous drag while rolling inside water/lava
	BallRollSlopeGravityScale            float64 = 0.71 // solid sphere rolling acceleration along slope (5/7 * g)
	BallRollStopSpeed                    float64 = 0.35 // speed threshold (m/s) below which a rolling ball settles
	BallRollHitMinSpeed                  float64 = 6.0  // minimum rolling speed (m/s) that still inflicts impact damage
)

// Initial ammo per catapult
const (
	InitialStoneCount   int = 12
	InitialPlumbumCount int = 8
)

// Map energy packs defaults
const (
	DefaultEnergyPackCount        int     = 24
	DefaultEnergyPackMax          int     = 32
	DefaultEnergyPackAmount       int     = 25
	DefaultEnergyPackRespawnTicks int     = 60
	EnergyPackRadius              float64 = 1.5
)

// Map ammo packs defaults (comparable density to energy packs)
const (
	DefaultAmmoPackCount        int     = 24
	DefaultAmmoPackMax          int     = 32
	DefaultAmmoPackRespawnTicks int     = 60
	AmmoPackRadius              float64 = 1.5
)

// Terrain obstacle pools (lava & water)
const (
	DefaultLavaPoolCount  int     = 8
	DefaultWaterPoolCount int     = 8
	LavaDamagePerTick     int     = 2    // HP lost per tick while inside a lava pool
	LavaFrictionBonus     float64 = 0.35 // viscous magma drag bonus
	WaterFrictionBonus    float64 = 0.85 // water drag bonus slowing vehicles
)

// Bunker fortress defaults
const (
	DefaultBunkerCount         int     = 1
	MaxBunkerCount             int     = 2
	BunkerSingleHalfSize       float64 = 42.0 // 84m x 84m when 1 bunker is active
	BunkerDualHalfSize         float64 = 36.0 // 72m x 72m each when 2 bunkers are active
	BunkerPadBlendMargin       float64 = 16.0 // smooth ramp transition from terrain to bunker floor
	BunkerWallThickness        float64 = 3.5
	BunkerWallHeight           float64 = 8.5
	BunkerGateWidth            float64 = 16.0
	BunkerGateHeight           float64 = 7.2
	BunkerRoofHeight           float64 = 8.8
	BunkerRoofThickness        float64 = 2.0
	BunkerWallHP               int     = 900
	BunkerGateHP               int     = 320
	BunkerBaffleHP             int     = 450
	BunkerRoofHP               int     = 4000
	BunkerCoreHP               int     = 500
	BunkerTurretHP             int     = 160
	BunkerMortarRangeMin       float64 = 52.0
	BunkerMortarRangeMax       float64 = 210.0
	BunkerMortarSplashRadius   float64 = 9.5
	BunkerMortarSplashDamage   int     = 28
	BunkerMortarCooldownTicks  int     = 48
	BunkerAutoRangeMax         float64 = 96.0
	BunkerAutoCooldownTicks    int     = 32
	BunkerInterceptorRangeMax  float64 = 115.0
	BunkerInterceptorCooldown  int     = 14
	BunkerLaserRangeMax        float64 = 44.0
	BunkerLaserDamage          int     = 16
	BunkerLaserCooldownTicks   int     = 22
	BunkerRewardMaxLifeBonus   int     = 50
	BunkerRewardHealAmount     int     = 80
	BunkerRewardMaxEnergyBonus int     = 40
	BunkerRewardEnergyRefill   int     = 60
	BunkerDeployRadius         float64 = 24.0 // proximity radius around captured bunker core to open deploy console
	BunkerDeployCooldownTicks  int     = 30   // 3.0s cooldown between allied vehicle deployments
	BunkerMaxAlliesPerBunker   int     = 4    // max simultaneously alive allied vehicles per captured bunker
	BunkerRepairCooldownTicks  int     = 20   // 2.0s cooldown between bunker console repair actions
	BunkerGateAutoOpenRadius   float64 = 15.0 // proximity radius for allied vehicles to auto-open captured blast gates
	RespawnDelayTicks          int     = 30   // 3.0s respawn countdown after vehicle destruction
)

// Energy & damage scaling
const (
	DamageScale            float64 = 0.0055 // damage = 0.5 * weight * speed^2 * DamageScale (avoids instant one-shots)
	WheelForceEnergyScale  float64 = 0.0003 // energy per tick per unit force (enables sustained high-speed maneuvering)
	AimEnergyPerDeg        float64 = 0.05  // energy per degree of turret rotation/elevation
	FireEnergyScale        float64 = 0.015 // energy = weight * speed * FireEnergyScale
	ReloadEnergyPerWeight  float64 = 0.2   // energy per unit ball weight
	PickUpEnergyPerWeight  float64 = 0.15  // energy per unit ball weight
	RepairEnergyPerLife    int     = 2     // energy cost per 1 life point repaired
	ScanEnergyBase         int     = 1
	FireSelfGraceTicks     int     = 3 // ticks after firing before ball can collide with shooter
	StepWaitTimeoutMs      int     = 5 // max wait per bot per tick for an instruction
)

// BallSpec returns the default (weight, size, radius) for a ball material.
func BallSpec(material ui.Material) (weight int, size int, radius float64) {
	switch material {
	case ui.Plumbum:
		return PlumbumWeight, PlumbumSize, PlumbumRadius
	default:
		return StoneWeight, StoneSize, StoneRadius
	}
}
