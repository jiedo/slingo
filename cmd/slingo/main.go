package main

import (
	"flag"
	"time"

	"slingo/ai/ibot"
	"slingo/core"
	"slingo/glog"
	"slingo/ui"
)

func main() {
	tickInterval := flag.Duration("tick", 50*time.Millisecond, "sleep duration per simulation tick (0 for max speed)")
	maxTicks := flag.Int("max-ticks", 2000, "maximum number of simulation ticks")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed for simulation")
	flag.Parse()
	_ = flag.Lookup("logtostderr").Value.Set("true")

	glog.Infof("This is a Catapults AI War platform (seed=%d, tick=%v, max-ticks=%d).",
		*seed, *tickInterval, *maxTicks)
	core.G_battle_ground.SetSeed(*seed)

	// Scatter a few neutral balls near the center of the arena
	core.G_battle_ground.NewBall(ui.Stone, ui.Vector{X: -3, Y: 2, Z: 0}, false)
	core.G_battle_ground.NewBall(ui.Stone, ui.Vector{X: 3, Y: -2, Z: 0}, false)
	core.G_battle_ground.NewBall(ui.Plumbum, ui.Vector{X: 0, Y: 0, Z: 0}, false)

	// Join two AI bots
	glog.Infof("bots are joining...")
	bots := []*ibot.Slingo{
		ibot.New("ibot-alpha"),
		ibot.New("ibot-beta"),
	}
	for _, bot := range bots {
		bot.Init()
		cata := core.G_battle_ground.New_catapult()
		cata.Bot = bot
		glog.Infof("bot(%s) in.", bot.GetName())
	}

	core.G_battle_ground.Start_all_catapults()
	glog.Infof("bots are all running now. begin cycle.")

	for core.G_battle_ground.Tick() < *maxTicks {
		core.G_battle_ground.Step_all_catapults()
		core.G_battle_ground.Update_ground()
		core.G_battle_ground.Refresh_ground()

		if core.G_battle_ground.IsGameOver() {
			break
		}
		if *tickInterval > 0 {
			time.Sleep(*tickInterval)
		}
	}

	core.G_battle_ground.Stop_all_catapults()
	glog.Infof("Battle finished!\n%s", core.G_battle_ground.Summary())
}
