package core

import (
	"math"
	"math/rand"
)

type ObstacleKind string

const (
	ObstacleLava  ObstacleKind = "lava"
	ObstacleWater ObstacleKind = "water"
)

type TerrainObstacle struct {
	ID     int
	Kind   ObstacleKind
	X      float64
	Y      float64
	Z      float64 // horizontal liquid surface height
	RimZ   float64 // level rim height around the basin
	Radius float64 // liquid surface radius
	Depth  float64 // basin depression depth below RimZ
}

type gaussianHill struct {
	cx     float64
	cy     float64
	height float64
	sigma  float64
}

type frictionPatch struct {
	cx    float64
	cy    float64
	delta float64 // positive = rougher (mud/sand), negative = slicker (ice/wet)
	sigma float64
}

// Terrain defines a continuous, differentiable 3D heightfield, spatially varying ground friction,
// and surface obstacle pools (lava and water).
type Terrain struct {
	flat      bool
	hills     []gaussianHill
	patches   []frictionPatch
	obstacles []TerrainObstacle
}

func NewTerrain(rng *rand.Rand, halfSize float64, flat bool) *Terrain {
	t := &Terrain{flat: flat}
	if rng == nil {
		return t
	}

	scale := halfSize / 160.0
	if scale < 0.5 {
		scale = 0.5
	}

	if !flat {
		// Generate rich rolling hills & ridges scaled to the arena size
		numHills := 12
		t.hills = make([]gaussianHill, 0, numHills)
		for i := 0; i < numHills; i++ {
			cx := (rng.Float64()*1.64 - 0.82) * halfSize
			cy := (rng.Float64()*1.64 - 0.82) * halfSize
			height := 4.5 + rng.Float64()*13.5 // [4.5, 18.0] meters
			sigma := (16.0 + rng.Float64()*24.0) * scale
			t.hills = append(t.hills, gaussianHill{
				cx:     cx,
				cy:     cy,
				height: height,
				sigma:  sigma,
			})
		}

		// Generate friction patches (slick and rough zones)
		numPatches := 10
		t.patches = make([]frictionPatch, 0, numPatches)
		for i := 0; i < numPatches; i++ {
			cx := (rng.Float64()*1.6 - 0.8) * halfSize
			cy := (rng.Float64()*1.6 - 0.8) * halfSize
			delta := -0.18 + rng.Float64()*0.55 // roughly [-0.18, +0.37] around base 0.30
			sigma := (16.0 + rng.Float64()*20.0) * scale
			t.patches = append(t.patches, frictionPatch{
				cx:    cx,
				cy:    cy,
				delta: delta,
				sigma: sigma,
			})
		}
	}

	// Generate lava and water obstacle pools across the arena
	t.generatePools(rng, halfSize, DefaultLavaPoolCount, DefaultWaterPoolCount)
	return t
}

func (t *Terrain) generatePools(rng *rand.Rand, halfSize float64, lavaCount, waterCount int) {
	kinds := make([]ObstacleKind, 0, lavaCount+waterCount)
	for i := 0; i < lavaCount; i++ {
		kinds = append(kinds, ObstacleLava)
	}
	for i := 0; i < waterCount; i++ {
		kinds = append(kinds, ObstacleWater)
	}

	t.obstacles = make([]TerrainObstacle, 0, len(kinds))
	nextID := 1
	maxPlacementSpan := halfSize * 0.74

	for _, kind := range kinds {
		for attempt := 0; attempt < 80; attempt++ {
			radius := 16.0 + rng.Float64()*14.0 // 16..30m radius
			if radius > halfSize*0.2 {
				radius = halfSize * 0.2
			}
			cx := (rng.Float64()*2.0 - 1.0) * maxPlacementSpan
			cy := (rng.Float64()*2.0 - 1.0) * maxPlacementSpan

			// Keep clear of the very center where neutral ammo clusters
			if math.Hypot(cx, cy) < radius+14.0 {
				continue
			}

			// Ensure non-overlapping basins (including their smooth rim collars)
			overlap := false
			for _, existing := range t.obstacles {
				minDist := (radius+existing.Radius)*1.55 + 10.0
				if math.Hypot(cx-existing.X, cy-existing.Y) < minDist {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}

			rimZ := t.baseHeightAt(cx, cy)
			depth := 2.2 + rng.Float64()*1.2
			surfaceZ := rimZ - 0.22
			t.obstacles = append(t.obstacles, TerrainObstacle{
				ID:     nextID,
				Kind:   kind,
				X:      math.Round(cx*100) / 100,
				Y:      math.Round(cy*100) / 100,
				Z:      math.Round(surfaceZ*100) / 100,
				RimZ:   math.Round(rimZ*100) / 100,
				Radius: math.Round(radius*100) / 100,
				Depth:  math.Round(depth*100) / 100,
			})
			nextID++
			break
		}
	}
}

// AddObstacle appends a custom obstacle pool (useful for deterministic scenarios & tests).
func (t *Terrain) AddObstacle(ob TerrainObstacle) {
	if t == nil {
		return
	}
	if ob.ID == 0 {
		ob.ID = len(t.obstacles) + 1
	}
	if ob.Depth <= 0 {
		ob.Depth = 2.4
	}
	if ob.RimZ == 0 && ob.Z == 0 {
		ob.RimZ = t.baseHeightAt(ob.X, ob.Y)
		ob.Z = ob.RimZ - 0.22
	}
	t.obstacles = append(t.obstacles, ob)
}

// Obstacles returns a copy of all terrain obstacles.
func (t *Terrain) Obstacles() []TerrainObstacle {
	if t == nil || len(t.obstacles) == 0 {
		return nil
	}
	out := make([]TerrainObstacle, len(t.obstacles))
	copy(out, t.obstacles)
	return out
}

// ObstacleAt returns the pool obstacle containing (x, y), or nil if on regular ground.
func (t *Terrain) ObstacleAt(x, y float64) *TerrainObstacle {
	if t == nil {
		return nil
	}
	for i := range t.obstacles {
		ob := &t.obstacles[i]
		if math.Hypot(x-ob.X, y-ob.Y) <= ob.Radius {
			return ob
		}
	}
	return nil
}

func (t *Terrain) baseHeightAt(x, y float64) float64 {
	if t == nil || t.flat {
		return 0
	}
	z := 0.0
	for _, h := range t.hills {
		dx := x - h.cx
		dy := y - h.cy
		inv2Sig2 := 1.0 / (2.0 * h.sigma * h.sigma)
		z += h.height * math.Exp(-(dx*dx+dy*dy)*inv2Sig2)
	}
	return z
}

// HeightAt returns the ground elevation Z at (x, y), including carved pool basins.
func (t *Terrain) HeightAt(x, y float64) float64 {
	if t == nil {
		return 0
	}
	z := t.baseHeightAt(x, y)
	for _, ob := range t.obstacles {
		d := math.Hypot(x-ob.X, y-ob.Y)
		blendR := ob.Radius * 1.48
		if d >= blendR {
			continue
		}
		if d <= ob.Radius {
			ratio := d / ob.Radius
			// Smooth parabolic basin floor below the level rim
			return ob.RimZ - ob.Depth*(1.0-ratio*ratio)
		}
		u := (d - ob.Radius) / (blendR - ob.Radius)
		s := u * u * (3.0 - 2.0*u) // smoothstep [0, 1]
		z = ob.RimZ*(1.0-s) + z*s
	}
	return z
}

// SlopeAt returns the partial derivatives (dZ/dx, dZ/dy) at (x, y).
func (t *Terrain) SlopeAt(x, y float64) (dhdx float64, dhdy float64) {
	if t == nil || (t.flat && len(t.obstacles) == 0) {
		return 0, 0
	}
	const eps = 0.05
	dhdx = (t.HeightAt(x+eps, y) - t.HeightAt(x-eps, y)) / (2.0 * eps)
	dhdy = (t.HeightAt(x, y+eps) - t.HeightAt(x, y-eps)) / (2.0 * eps)
	return dhdx, dhdy
}

// FrictionAt returns the local ground friction coefficient at (x, y), including pool drag.
func (t *Terrain) FrictionAt(x, y float64) float64 {
	mu := GroundFriction
	if t == nil {
		return mu
	}
	if !t.flat {
		for _, p := range t.patches {
			dx := x - p.cx
			dy := y - p.cy
			inv2Sig2 := 1.0 / (2.0 * p.sigma * p.sigma)
			mu += p.delta * math.Exp(-(dx*dx+dy*dy)*inv2Sig2)
		}
		mu = clampFloat(mu, 0.10, 0.75)
	}
	if ob := t.ObstacleAt(x, y); ob != nil {
		switch ob.Kind {
		case ObstacleWater:
			mu += WaterFrictionBonus
		case ObstacleLava:
			mu += LavaFrictionBonus
		}
	}
	return mu
}

// SampleGrid samples height and friction on a regular gridSize x gridSize lattice over [-halfSize, halfSize]^2.
// Index layout: row-major with row 0 at y = -halfSize and col 0 at x = -halfSize.
func (t *Terrain) SampleGrid(halfSize float64, gridSize int) *TerrainSnapshot {
	if gridSize < 2 {
		gridSize = 2
	}
	total := gridSize * gridSize
	heights := make([]float64, total)
	frictions := make([]float64, total)
	minH := math.Inf(1)
	maxH := math.Inf(-1)

	span := halfSize * 2.0
	for row := 0; row < gridSize; row++ {
		y := -halfSize + span*float64(row)/float64(gridSize-1)
		for col := 0; col < gridSize; col++ {
			x := -halfSize + span*float64(col)/float64(gridSize-1)
			h := math.Round(t.HeightAt(x, y)*100) / 100
			f := math.Round(t.FrictionAt(x, y)*100) / 100
			idx := row*gridSize + col
			heights[idx] = h
			frictions[idx] = f
			if h < minH {
				minH = h
			}
			if h > maxH {
				maxH = h
			}
		}
	}

	obs := make([]ObstacleSnapshot, 0, len(t.obstacles))
	for _, ob := range t.obstacles {
		obs = append(obs, ObstacleSnapshot{
			ID:     ob.ID,
			Kind:   string(ob.Kind),
			X:      ob.X,
			Y:      ob.Y,
			Z:      ob.Z,
			Radius: ob.Radius,
			Depth:  ob.Depth,
		})
	}

	return &TerrainSnapshot{
		GridSize:  gridSize,
		MinHeight: minH,
		MaxHeight: maxH,
		Heights:   heights,
		Frictions: frictions,
		Obstacles: obs,
	}
}
