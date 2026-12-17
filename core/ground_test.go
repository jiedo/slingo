package core

import (
	"testing"

	"slingo/ui"
)

type noopBot struct{ name string }

func (b *noopBot) GetName() string           { return b.name }
func (b *noopBot) Init()                     {}
func (b *noopBot) Start(chan ui.Command)     {}
func (b *noopBot) Stop()                     {}

func TestNewGroundIsolation(t *testing.T) {
	g1 := NewGround()
	g1.SetSeed(101)
	g1.ConfigureEnvironment("hills", true)

	g2 := NewGround()
	g2.SetSeed(202)
	g2.ConfigureEnvironment("flat", false)

	c1 := g1.New_catapult_at(0, 2)
	c1.Bot = &noopBot{name: "alpha"}
	c2 := g1.New_catapult_at(1, 2)
	c2.Bot = &noopBot{name: "beta"}

	c3 := g2.New_catapult_at(0, 2)
	c3.Bot = &noopBot{name: "gamma"}
	c4 := g2.New_catapult_at(1, 2)
	c4.Bot = &noopBot{name: "delta"}

	g1.Start_all_catapults()
	g2.Start_all_catapults()
	defer g1.Stop_all_catapults()
	defer g2.Stop_all_catapults()

	for i := 0; i < 5; i++ {
		g1.Step_all_catapults()
		g1.Update_ground()
		g1.Refresh_ground()
	}

	if g1.Tick() != 5 {
		t.Fatalf("expected g1 tick=5, got %d", g1.Tick())
	}
	if g2.Tick() != 0 {
		t.Fatalf("expected g2 tick=0 (isolated from g1), got %d", g2.Tick())
	}
	if len(g1.Snapshot().Catapults) != 2 || len(g2.Snapshot().Catapults) != 2 {
		t.Fatalf("unexpected catapult counts: g1=%d g2=%d", len(g1.Snapshot().Catapults), len(g2.Snapshot().Catapults))
	}
	if g1.Snapshot().Catapults[0].Name != "alpha" || g2.Snapshot().Catapults[0].Name != "gamma" {
		t.Fatalf("ground instances leaked catapult names")
	}
}
