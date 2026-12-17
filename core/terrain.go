package core

import (
	"math"
	"math/rand"
)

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

// Terrain defines a continuous, differentiable 3D heightfield and spatially varying ground friction.
type Terrain struct {
	flat    bool
	hills   []gaussianHill
	patches []frictionPatch
}

func NewTerrain(rng *rand.Rand, halfSize float64, flat bool) *Terrain {
	t := &Terrain{flat: flat}
	if flat || rng == nil {
		return t
	}

	// Generate 7 smooth hills/valleys across the arena
	numHills := 7
	t.hills = make([]gaussianHill, 0, numHills)
	for i := 0; i < numHills; i++ {
		cx := (rng.Float64()*1.6 - 0.8) * halfSize
		cy := (rng.Float64()*1.6 - 0.8) * halfSize
		height := 3.5 + rng.Float64()*8.5 // [3.5, 12.0] meters
		sigma := 14.0 + rng.Float64()*22.0
		t.hills = append(t.hills, gaussianHill{
			cx:     cx,
			cy:     cy,
			height: height,
			sigma:  sigma,
		})
	}

	// Generate 6 friction patches (slick and rough zones)
	numPatches := 6
	t.patches = make([]frictionPatch, 0, numPatches)
	for i := 0; i < numPatches; i++ {
		cx := (rng.Float64()*1.6 - 0.8) * halfSize
		cy := (rng.Float64()*1.6 - 0.8) * halfSize
		delta := -0.18 + rng.Float64()*0.55 // roughly [-0.18, +0.37] around base 0.30
		sigma := 16.0 + rng.Float64()*20.0
		t.patches = append(t.patches, frictionPatch{
			cx:    cx,
			cy:    cy,
			delta: delta,
			sigma: sigma,
		})
	}

	return t
}

// HeightAt returns the ground elevation Z at (x, y).
func (t *Terrain) HeightAt(x, y float64) float64 {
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

// SlopeAt returns the partial derivatives (dZ/dx, dZ/dy) at (x, y).
func (t *Terrain) SlopeAt(x, y float64) (dhdx float64, dhdy float64) {
	if t == nil || t.flat {
		return 0, 0
	}
	for _, h := range t.hills {
		dx := x - h.cx
		dy := y - h.cy
		sig2 := h.sigma * h.sigma
		val := h.height * math.Exp(-(dx*dx+dy*dy)/(2.0*sig2))
		dhdx += -val * dx / sig2
		dhdy += -val * dy / sig2
	}
	return dhdx, dhdy
}

// FrictionAt returns the local ground friction coefficient at (x, y).
func (t *Terrain) FrictionAt(x, y float64) float64 {
	mu := GroundFriction
	if t == nil || t.flat {
		return mu
	}
	for _, p := range t.patches {
		dx := x - p.cx
		dy := y - p.cy
		inv2Sig2 := 1.0 / (2.0 * p.sigma * p.sigma)
		mu += p.delta * math.Exp(-(dx*dx+dy*dy)*inv2Sig2)
	}
	return clampFloat(mu, 0.10, 0.75)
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

	return &TerrainSnapshot{
		GridSize:  gridSize,
		MinHeight: minH,
		MaxHeight: maxH,
		Heights:   heights,
		Frictions: frictions,
	}
}
