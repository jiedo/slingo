package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"slingo/ai/ibot"
	"slingo/core"
	"slingo/glog"
	"slingo/ui"
	"slingo/viz"
)

func main() {
	tickInterval := flag.Duration("tick", 50*time.Millisecond, "sleep duration per simulation tick (0 for max speed)")
	maxTicks := flag.Int("max-ticks", 2000, "maximum number of simulation ticks")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed for simulation")
	terrainMode := flag.String("terrain", "hills", "terrain mode: hills or flat")
	windEnabled := flag.Bool("wind", true, "enable dynamic wind field")
	recordPath := flag.String("record", "", "optional path to record battle frames as .jsonl")
	serveAddr := flag.String("serve", "", "optional HTTP address for live 2D viewer/replayer (e.g. :8080)")
	flag.Parse()
	_ = flag.Lookup("logtostderr").Value.Set("true")

	var recorder *viz.Recorder
	if *recordPath != "" {
		var err error
		recorder, err = viz.NewRecorder(*recordPath)
		if err != nil {
			glog.Errorf("failed to create recorder %s: %v", *recordPath, err)
			os.Exit(1)
		}
		defer func() {
			if err := recorder.Close(); err != nil {
				glog.Errorf("failed to close recorder: %v", err)
			}
		}()
		glog.Infof("recording battle frames to %s", *recordPath)
	}

	var hub *viz.Hub
	if *serveAddr != "" {
		hub = viz.NewHub()
		if err := hub.Start(*serveAddr); err != nil {
			glog.Errorf("failed to start viewer server on %s: %v", *serveAddr, err)
			os.Exit(1)
		}
		glog.Infof("2D viewer & replayer listening at http://%s", hub.Addr())
	}

	glog.Infof("This is a Catapults AI War platform (seed=%d, terrain=%s, wind=%v, tick=%v, max-ticks=%d).",
		*seed, *terrainMode, *windEnabled, *tickInterval, *maxTicks)
	core.G_battle_ground.SetSeed(*seed)
	core.G_battle_ground.ConfigureEnvironment(*terrainMode, *windEnabled)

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

	emitSnapshot := func() {
		if recorder == nil && hub == nil {
			return
		}
		snap := core.G_battle_ground.Snapshot()
		if recorder != nil {
			if err := recorder.Write(snap); err != nil {
				glog.Errorf("failed to write frame snapshot: %v", err)
			}
		}
		if hub != nil {
			hub.Publish(snap)
		}
	}

	core.G_battle_ground.Start_all_catapults()
	glog.Infof("bots are all running now. begin cycle.")

	// Emit initial frame (tick 0)
	emitSnapshot()

	for core.G_battle_ground.Tick() < *maxTicks {
		core.G_battle_ground.Step_all_catapults()
		core.G_battle_ground.Update_ground()
		emitSnapshot()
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

	if hub != nil {
		glog.Infof("Viewer server still running at http://%s for replay (press Ctrl+C to exit).", hub.Addr())
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = hub.Shutdown(ctx)
	}
}
