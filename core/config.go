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
	GroundFriction    float64 = 0.3   // baseline ground friction coefficient
	AirDrag           float64 = 0.02  // aerodynamic drag coefficient
	ArenaHalfSize     float64 = 160.0 // arena spans [-ArenaHalfSize, ArenaHalfSize] on X and Y
	TerrainGridSize   int     = 51    // terrain snapshot sample resolution (51x51)
	MaxWindSpeed      float64 = 8.0   // max horizontal wind speed (m/s)
	WindChangeRate    float64 = 0.25  // per-tick wind speed drift amplitude
	SlopeGravityScale float64 = 0.25  // gravity scale along terrain slope (felt on hills without stalling)
)

// Catapult defaults
const (
	DefaultLife           int     = 100
	DefaultMaxLife        int     = 100
	DefaultEnergy         int     = 100
	DefaultCapacityEnergy int     = 100
	EnergyRegenPerTick    int     = 0
	DefaultWeight         int     = 200
	DefaultCapacityWeight int     = 150
	DefaultCapacitySize   int     = 100
	CatapultRadius        float64 = 2.0
	WheelBase             float64 = 2.0
	PickUpRadius          float64 = 5.0
	MuzzleHeight          float64 = 1.0
	MaxWheelForce         float64 = 200.0
	WheelThrustScale      float64 = 2.8 // propulsion multiplier for snappier vehicle speed
	WheelTurnScale        float64 = 1.8 // differential steering responsiveness multiplier
	MaxFireSpeed          float64 = 75.0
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

// Initial ammo per catapult
const (
	InitialStoneCount   int = 4
	InitialPlumbumCount int = 2
)

// Map energy packs defaults
const (
	DefaultEnergyPackCount        int     = 9
	DefaultEnergyPackMax          int     = 12
	DefaultEnergyPackAmount       int     = 20
	DefaultEnergyPackRespawnTicks int     = 80
	EnergyPackRadius              float64 = 1.5
)

// Energy & damage scaling
const (
	DamageScale            float64 = 0.01  // damage = 0.5 * weight * speed^2 * DamageScale
	WheelForceEnergyScale  float64 = 0.0005 // energy per tick per unit force (accumulated smoothly)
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
