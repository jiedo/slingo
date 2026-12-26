package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"slingo/ai/bots"
	"slingo/comms"
	"slingo/core"
	"slingo/engine"
	"slingo/glog"
	"slingo/remote"
	"slingo/viz"
)

func main() {
	tickInterval := flag.Duration("tick", 50*time.Millisecond, "sleep duration per simulation tick (0 for max speed)")
	maxTicks := flag.Int("max-ticks", 2000000, "maximum number of simulation ticks")
	seed := flag.Int64("seed", 0, "random seed for simulation (0 for auto random)")
	terrainMode := flag.String("terrain", "hills", "terrain mode: hills or flat")
	windEnabled := flag.Bool("wind", true, "enable dynamic wind field")
	energyRegen := flag.Float64("energy-regen", float64(core.EnergyRegenPerTick), "energy regenerated per tick per alive bot (0 disables passive energy recovery)")
	energyPacks := flag.Bool("energy-packs", true, "spawn collectible energy packs on the map")
	energyPackAmount := flag.Int("energy-pack-amount", core.DefaultEnergyPackAmount, "energy restored per collected energy pack")
	energyPackRespawn := flag.Int("energy-pack-respawn", core.DefaultEnergyPackRespawnTicks, "ticks between respawning a map energy pack")
	ammoPacks := flag.Bool("ammo-packs", true, "spawn collectible ammo packs on the map that refill ammo to full")
	ammoPackRespawn := flag.Int("ammo-pack-respawn", core.DefaultAmmoPackRespawnTicks, "ticks between respawning a map ammo pack")
	repairEnabled := flag.Bool("repair", true, "enable bot life repair command (false disables life recovery)")
	repairCost := flag.Int("repair-cost", core.RepairEnergyPerLife, "energy cost per 1 life point repaired")
	bunkerCount := flag.Int("bunkers", core.DefaultBunkerCount, "number of fortified bunkers on the map (0, 1, or 2)")
	botsFlag := flag.String("bots", "", "comma-separated built-in AI roster (e.g. sniper,brawler,dodger,interceptor,scavenger)")
	listBots := flag.Bool("list-bots", false, "list all available built-in AI types and exit")
	localBots := flag.Int("local-bots", 2, "number of built-in ibot instances (used when -bots is empty)")
	remoteBots := flag.Int("remote-bots", 0, "number of external HTTP bots to wait for before starting")
	recordPath := flag.String("record", "", "optional path to record battle frames as .jsonl")
	serveAddr := flag.String("serve", "", "optional HTTP address for live 2D/3D viewer & control/AI API (e.g. :8080)")
	idleMode := flag.Bool("idle", false, "in -serve mode, wait for web/API /api/match/start instead of auto-starting match #1")
	flag.Parse()
	_ = flag.Lookup("logtostderr").Value.Set("true")

	if *listBots {
		fmt.Println("Available built-in AI bots (use with -bots=kind1,kind2,...):")
		for _, spec := range bots.ListSpecs() {
			fmt.Printf("  %-12s %s\n", spec.Name, spec.Description)
		}
		return
	}

	botKinds, err := engine.ParseBotKinds(*botsFlag, *localBots)
	if err != nil {
		glog.Errorf("invalid -bots flag: %v", err)
		os.Exit(1)
	}

	if *remoteBots > 0 && *serveAddr == "" {
		*serveAddr = ":8080"
	}

	defaultCfg := engine.MatchConfig{
		Seed:          *seed,
		Terrain:       *terrainMode,
		Wind:          *windEnabled,
		Bots:          botKinds,
		RemoteBots:    *remoteBots,
		TickMs:        int(*tickInterval / time.Millisecond),
		MaxTicks:      *maxTicks,
		EnergyRegen:       *energyRegen,
		EnergyPacks:       energyPacks,
		EnergyPackAmount:  *energyPackAmount,
		EnergyPackRespawn: *energyPackRespawn,
		AmmoPacks:         ammoPacks,
		AmmoPackRespawn:   *ammoPackRespawn,
		RepairEnabled:     *repairEnabled,
		RepairCost:        *repairCost,
		Bunkers:           bunkerCount,
	}

	// Validate config upfront so invalid flags fail fast
	if _, err := defaultCfg.Normalize(); err != nil {
		glog.Errorf("invalid match configuration: %v", err)
		os.Exit(1)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Mode 1: Pure Headless One-Shot Mode (no HTTP server)
	if *serveAddr == "" {
		var recorder *viz.Recorder
		if *recordPath != "" {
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

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			<-sigCh
			glog.Infof("Interrupt signal received, stopping simulation...")
			cancel()
		}()

		var onFrame func(core.FrameSnapshot)
		if recorder != nil {
			onFrame = func(snap core.FrameSnapshot) {
				if err := recorder.Write(snap); err != nil {
					glog.Errorf("failed to write frame snapshot: %v", err)
				}
			}
		}

		res, err := engine.RunMatch(ctx, defaultCfg, nil, onFrame, nil)
		cancel()
		if err != nil {
			glog.Errorf("match failed: %v", err)
			os.Exit(1)
		}
		glog.Infof("Battle finished!\n%s", res.Summary)
		return
	}

	// Mode 2: Interactive Server / Control Plane Mode (-serve)
	hub := viz.NewHub()
	remoteMgr := remote.NewManager(*remoteBots)
	remoteMgr.RegisterRoutes(hub.RegisterHandler)

	sessionMgr := engine.NewSessionManager(defaultCfg, hub, remoteMgr, *recordPath)
	sessionMgr.RegisterRoutes(hub.RegisterHandler)

	// Optional battlefield radio plugin (DeepSeek live chat + Doubao TTS proxy, zero core intrusion)
	comms.NewHandler(".").RegisterRoutes(hub.RegisterHandler)

	if err := hub.Start(*serveAddr); err != nil {
		glog.Errorf("failed to start viewer/API server on %s: %v", *serveAddr, err)
		os.Exit(1)
	}
	glog.Infof("2D viewer: http://%s/ | 3D viewer: http://%s/3d", hub.Addr(), hub.Addr())
	glog.Infof("Control API: GET http://%s/api/meta | POST http://%s/api/match/start | POST http://%s/api/match/stop",
		hub.Addr(), hub.Addr(), hub.Addr())

	if !*idleMode {
		var initialReq engine.StartRequest
		if *seed != 0 {
			s := *seed
			initialReq.Seed = &s
		}
		if _, err := sessionMgr.StartMatch(initialReq); err != nil {
			glog.Errorf("failed to start initial match: %v", err)
			os.Exit(1)
		}
	} else {
		glog.Infof("Server started in idle mode. Waiting for web UI or POST /api/match/start...")
	}

	<-sigCh
	glog.Infof("Shutting down...")
	sessionMgr.StopMatch()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = hub.Shutdown(ctx)
}
