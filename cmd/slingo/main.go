package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"slingo/ai/ibot"
	"slingo/core"
	"slingo/glog"
	"slingo/remote"
	"slingo/ui"
	"slingo/viz"
)

func localBotName(idx int) string {
	names := []string{"ibot-alpha", "ibot-beta", "ibot-gamma", "ibot-delta"}
	if idx < len(names) {
		return names[idx]
	}
	return fmt.Sprintf("ibot-%d", idx+1)
}

func main() {
	tickInterval := flag.Duration("tick", 50*time.Millisecond, "sleep duration per simulation tick (0 for max speed)")
	maxTicks := flag.Int("max-ticks", 2000, "maximum number of simulation ticks")
	seed := flag.Int64("seed", time.Now().UnixNano(), "random seed for simulation")
	terrainMode := flag.String("terrain", "hills", "terrain mode: hills or flat")
	windEnabled := flag.Bool("wind", true, "enable dynamic wind field")
	localBots := flag.Int("local-bots", 2, "number of built-in ibot instances")
	remoteBots := flag.Int("remote-bots", 0, "number of external HTTP bots to wait for before starting")
	recordPath := flag.String("record", "", "optional path to record battle frames as .jsonl")
	serveAddr := flag.String("serve", "", "optional HTTP address for live 2D/3D viewer & remote AI API (e.g. :8080)")
	flag.Parse()
	_ = flag.Lookup("logtostderr").Value.Set("true")

	if *remoteBots > 0 && *serveAddr == "" {
		*serveAddr = ":8080"
	}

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

	var remoteMgr *remote.Manager
	if *remoteBots > 0 {
		remoteMgr = remote.NewManager(*remoteBots)
	}

	var hub *viz.Hub
	if *serveAddr != "" {
		hub = viz.NewHub()
		if remoteMgr != nil {
			remoteMgr.RegisterRoutes(hub.RegisterHandler)
		}
		if err := hub.Start(*serveAddr); err != nil {
			glog.Errorf("failed to start viewer/API server on %s: %v", *serveAddr, err)
			os.Exit(1)
		}
		glog.Infof("2D viewer: http://%s/ | 3D viewer: http://%s/3d", hub.Addr(), hub.Addr())
	}

	glog.Infof("This is a Catapults AI War platform (seed=%d, terrain=%s, wind=%v, tick=%v, max-ticks=%d).",
		*seed, *terrainMode, *windEnabled, *tickInterval, *maxTicks)
	core.G_battle_ground.SetSeed(*seed)
	core.G_battle_ground.ConfigureEnvironment(*terrainMode, *windEnabled)

	// Scatter a few neutral balls near the center of the arena
	core.G_battle_ground.NewBall(ui.Stone, ui.Vector{X: -3, Y: 2, Z: 0}, false)
	core.G_battle_ground.NewBall(ui.Stone, ui.Vector{X: 3, Y: -2, Z: 0}, false)
	core.G_battle_ground.NewBall(ui.Plumbum, ui.Vector{X: 0, Y: 0, Z: 0}, false)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Join built-in local bots
	glog.Infof("bots are joining (local=%d, remote=%d)...", *localBots, *remoteBots)
	for i := 0; i < *localBots; i++ {
		bot := ibot.New(localBotName(i))
		bot.Init()
		cata := core.G_battle_ground.New_catapult()
		cata.Bot = bot
		glog.Infof("local bot(%s) in.", bot.GetName())
	}

	// Wait for external HTTP bots if requested
	if remoteMgr != nil {
		glog.Infof("waiting for %d remote bot(s) to POST http://%s/api/ai/join ...", *remoteBots, hub.Addr())
		waitCtx, cancelWait := context.WithCancel(context.Background())
		go func() {
			<-sigCh
			cancelWait()
		}()
		joined, err := remoteMgr.WaitAllJoined(waitCtx)
		cancelWait()
		if err != nil {
			glog.Infof("cancelled while waiting for remote bots.")
			if hub != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				_ = hub.Shutdown(ctx)
				cancel()
			}
			return
		}
		for _, rb := range joined {
			cata := core.G_battle_ground.New_catapult()
			cata.Bot = rb
			glog.Infof("remote bot(%s, id=%s) in.", rb.GetName(), rb.ID())
		}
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
		glog.Infof("Viewer server still running at http://%s/ (and /3d) for replay (press Ctrl+C to exit).", hub.Addr())
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = hub.Shutdown(ctx)
	}
}
