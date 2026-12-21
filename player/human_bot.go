package player

import (
	"math"
	"strings"
	"sync"
	"time"

	"slingo/core"
	"slingo/ui"
)

const (
	maxQueuedActions  = 8
	runForceEpsilon   = 4.0
	aimDirEpsilon     = 1.5
	aimElevEpsilon    = 1.0
	inputWatchdogDur  = 650 * time.Millisecond
	watchdogCheckTick = 200 * time.Millisecond
)

// ActionRequest represents a one-shot player command (fire, reload, pick_up, etc.).
type ActionRequest struct {
	Name         string   `json:"name"`
	Speed        float64  `json:"speed,omitempty"`
	Material     string   `json:"material,omitempty"`
	Number       int      `json:"number,omitempty"`
	LifePoint    int      `json:"life_point,omitempty"`
	AutoReload   *bool    `json:"auto_reload,omitempty"`
	AimDirection *float64 `json:"aim_direction,omitempty"`
	AimElevation *float64 `json:"aim_elevation,omitempty"`
	Direction    float64  `json:"direction,omitempty"`
	Scope        float64  `json:"scope,omitempty"`
	Distance     float64  `json:"distance,omitempty"`
}

// InputPayload carries continuous control state (overwritten) and discrete actions (queued).
type InputPayload struct {
	PlayerID        string          `json:"player_id"`
	LeftWheelForce  *float64        `json:"left_wheel_force,omitempty"`
	RightWheelForce *float64        `json:"right_wheel_force,omitempty"`
	AimDirection    *float64        `json:"aim_direction,omitempty"`
	AimElevation    *float64        `json:"aim_elevation,omitempty"`
	TurretLocked    *bool           `json:"turret_locked,omitempty"`
	PreferredAmmo   string          `json:"preferred_ammo,omitempty"`
	Actions         []ActionRequest `json:"actions,omitempty"`
}

// HumanBot adapts real-time browser gamepad/keyboard controls to Slingo's ui.AI interface.
// Continuous inputs use latest-state-wins semantics to avoid command queue lag.
type HumanBot struct {
	id   string
	name string

	mu sync.Mutex

	desiredLeft   float64
	desiredRight  float64
	hasRunDesired bool

	desiredAimDir  float64
	desiredAimElev float64
	hasAimDesired  bool
	turretLocked   bool

	lastSentLeft    float64
	lastSentRight   float64
	lastSentAimDir  float64
	lastSentAimElev float64
	hasSentAim      bool

	preferredMat ui.Material
	actions      []ActionRequest
	lastInputAt  time.Time

	notifyCh chan struct{}
	stopCh   chan struct{}
	stopOnce sync.Once
}

func NewHumanBot(id, name string) *HumanBot {
	return &HumanBot{
		id:           id,
		name:         name,
		turretLocked: false,
		preferredMat: ui.Stone,
		notifyCh:     make(chan struct{}, 1),
		stopCh:       make(chan struct{}),
	}
}

func (b *HumanBot) ID() string {
	return b.id
}

func (b *HumanBot) GetName() string {
	return b.name
}

func (b *HumanBot) Init() {}

func (b *HumanBot) Stop() {
	b.stopOnce.Do(func() {
		close(b.stopCh)
	})
}

func (b *HumanBot) IsStopped() bool {
	select {
	case <-b.stopCh:
		return true
	default:
		return false
	}
}

func (b *HumanBot) wake() {
	select {
	case b.notifyCh <- struct{}{}:
	default:
	}
}

// ApplyInput updates desired continuous controls and enqueues any discrete actions.
func (b *HumanBot) ApplyInput(in InputPayload) {
	b.mu.Lock()
	if in.LeftWheelForce != nil || in.RightWheelForce != nil {
		if in.LeftWheelForce != nil {
			b.desiredLeft = clampFloat(*in.LeftWheelForce, -core.MaxWheelForce, core.MaxWheelForce)
		}
		if in.RightWheelForce != nil {
			b.desiredRight = clampFloat(*in.RightWheelForce, -core.MaxWheelForce, core.MaxWheelForce)
		}
		b.hasRunDesired = true
	}
	if in.TurretLocked != nil {
		b.turretLocked = *in.TurretLocked
	}
	if in.AimDirection != nil || in.AimElevation != nil {
		if in.AimDirection != nil {
			b.desiredAimDir = normalizeAngle(*in.AimDirection)
		}
		if in.AimElevation != nil {
			b.desiredAimElev = clampFloat(*in.AimElevation, 0.0, 89.0)
		}
		b.hasAimDesired = true
	}
	if strings.TrimSpace(in.PreferredAmmo) != "" {
		b.preferredMat = parseMaterialString(in.PreferredAmmo)
	}
	for _, act := range in.Actions {
		if len(b.actions) >= maxQueuedActions {
			// Drop oldest action to keep controls responsive
			b.actions = b.actions[1:]
		}
		b.actions = append(b.actions, act)
	}
	b.lastInputAt = time.Now()
	b.mu.Unlock()

	b.wake()
}

func (b *HumanBot) sendCmd(commandChan chan ui.Command, name string, param interface{}) (interface{}, bool) {
	resCh := make(chan interface{}, 1)
	cmd := ui.Command{
		Name:        name,
		Result_chan: resCh,
		Parameter:   param,
	}
	select {
	case commandChan <- cmd:
	case <-b.stopCh:
		return nil, false
	}
	select {
	case res := <-resCh:
		return res, true
	case <-b.stopCh:
		return nil, false
	}
}

func (b *HumanBot) Start(commandChan chan ui.Command) {
	watchdog := time.NewTicker(watchdogCheckTick)
	defer watchdog.Stop()

	for {
		if b.IsStopped() {
			return
		}

		// 1. Highest priority: discrete player actions
		if act, ok := b.popAction(); ok {
			if !b.executeAction(commandChan, act) {
				return
			}
			continue
		}

		// 2. Check watchdog: if browser went silent while moving, zero wheel forces safely
		b.checkWatchdog()

		// 3. Wheel force delta
		if left, right, ok := b.takeRunDelta(); ok {
			res, alive := b.sendCmd(commandChan, "run", ui.ParaRun{
				Left_wheel_force:  left,
				Right_wheel_force: right,
			})
			if !alive {
				return
			}
			if okBool, _ := res.(bool); okBool {
				b.mu.Lock()
				b.lastSentLeft = left
				b.lastSentRight = right
				b.mu.Unlock()
			}
			continue
		}

		// 4. Aim delta
		if dir, elev, ok := b.takeAimDelta(); ok {
			res, alive := b.sendCmd(commandChan, "aim", ui.ParaAim{
				Direction: dir,
				Elevation: elev,
			})
			if !alive {
				return
			}
			if okBool, _ := res.(bool); okBool {
				b.mu.Lock()
				b.lastSentAimDir = dir
				b.lastSentAimElev = elev
				b.hasSentAim = true
				b.mu.Unlock()
			}
			continue
		}

		// 5. Idle until next input or watchdog check
		select {
		case <-b.notifyCh:
		case <-watchdog.C:
		case <-b.stopCh:
			return
		}
	}
}

func (b *HumanBot) popAction() (ActionRequest, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.actions) == 0 {
		return ActionRequest{}, false
	}
	act := b.actions[0]
	b.actions = b.actions[1:]
	return act, true
}

func (b *HumanBot) checkWatchdog() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.lastInputAt.IsZero() {
		return
	}
	if time.Since(b.lastInputAt) > inputWatchdogDur {
		if b.desiredLeft != 0 || b.desiredRight != 0 || b.lastSentLeft != 0 || b.lastSentRight != 0 {
			b.desiredLeft = 0
			b.desiredRight = 0
			b.hasRunDesired = true
		}
	}
}

func (b *HumanBot) takeRunDelta() (float64, float64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.hasRunDesired {
		return 0, 0, false
	}
	stopping := b.desiredLeft == 0 && b.desiredRight == 0 && (b.lastSentLeft != 0 || b.lastSentRight != 0)
	changed := math.Abs(b.desiredLeft-b.lastSentLeft) >= runForceEpsilon ||
		math.Abs(b.desiredRight-b.lastSentRight) >= runForceEpsilon
	if !stopping && !changed {
		return 0, 0, false
	}
	return b.desiredLeft, b.desiredRight, true
}

func (b *HumanBot) takeAimDelta() (float64, float64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.hasAimDesired {
		return 0, 0, false
	}
	if !b.hasSentAim {
		return b.desiredAimDir, b.desiredAimElev, true
	}
	if b.turretLocked {
		// When turret yaw is locked to chassis heading, physics keeps aim_direction synced;
		// only send an aim command when elevation changes.
		if math.Abs(b.desiredAimElev-b.lastSentAimElev) >= aimElevEpsilon {
			return b.desiredAimDir, b.desiredAimElev, true
		}
		return 0, 0, false
	}
	if shortestAngleDiff(b.desiredAimDir, b.lastSentAimDir) >= aimDirEpsilon ||
		math.Abs(b.desiredAimElev-b.lastSentAimElev) >= aimElevEpsilon {
		return b.desiredAimDir, b.desiredAimElev, true
	}
	return 0, 0, false
}

func (b *HumanBot) executeAction(commandChan chan ui.Command, act ActionRequest) bool {
	name := strings.ToLower(strings.TrimSpace(act.Name))
	switch name {
	case "fire":
		speed := act.Speed
		if speed <= 0 {
			speed = 45.0
		}
		if speed > core.MaxFireSpeed {
			speed = core.MaxFireSpeed
		}
		// Apply exact aim right before firing (prefer explicit action aim, fallback to desired aim with tight precision)
		var targetDir, targetElev float64
		needAim := false
		b.mu.Lock()
		if act.AimDirection != nil && act.AimElevation != nil {
			targetDir = normalizeAngle(*act.AimDirection)
			targetElev = clampFloat(*act.AimElevation, 0.0, 89.0)
			if !b.hasSentAim || shortestAngleDiff(targetDir, b.lastSentAimDir) >= 0.15 || math.Abs(targetElev-b.lastSentAimElev) >= 0.15 {
				needAim = true
			}
		} else if b.hasAimDesired {
			targetDir = b.desiredAimDir
			targetElev = b.desiredAimElev
			if b.turretLocked {
				if !b.hasSentAim || math.Abs(targetElev-b.lastSentAimElev) >= 0.15 {
					needAim = true
				}
			} else if !b.hasSentAim || shortestAngleDiff(targetDir, b.lastSentAimDir) >= 0.15 || math.Abs(targetElev-b.lastSentAimElev) >= 0.15 {
				needAim = true
			}
		}
		b.mu.Unlock()

		if needAim {
			res, alive := b.sendCmd(commandChan, "aim", ui.ParaAim{Direction: targetDir, Elevation: targetElev})
			if !alive {
				return false
			}
			if okBool, _ := res.(bool); okBool {
				b.mu.Lock()
				b.lastSentAimDir = targetDir
				b.lastSentAimElev = targetElev
				b.hasSentAim = true
				b.mu.Unlock()
			}
		}

		res, alive := b.sendCmd(commandChan, "fire", speed)
		if !alive {
			return false
		}
		fired, _ := res.(bool)
		autoReload := act.AutoReload == nil || *act.AutoReload
		if !fired && autoReload {
			b.mu.Lock()
			pref := b.preferredMat
			b.mu.Unlock()
			if strings.TrimSpace(act.Material) != "" {
				pref = parseMaterialString(act.Material)
			}
			other := ui.Plumbum
			if pref == ui.Plumbum {
				other = ui.Stone
			}
			relRes, alive := b.sendCmd(commandChan, "reload", pref)
			if !alive {
				return false
			}
			loaded, _ := relRes.(bool)
			if !loaded {
				relRes, alive = b.sendCmd(commandChan, "reload", other)
				if !alive {
					return false
				}
				loaded, _ = relRes.(bool)
			}
			if loaded {
				_, alive = b.sendCmd(commandChan, "fire", speed)
				if !alive {
					return false
				}
			}
		}
		return true

	case "reload":
		b.mu.Lock()
		mat := b.preferredMat
		b.mu.Unlock()
		if strings.TrimSpace(act.Material) != "" {
			mat = parseMaterialString(act.Material)
		}
		_, alive := b.sendCmd(commandChan, "reload", mat)
		return alive

	case "pick_up":
		num := act.Number
		if num <= 0 {
			num = 2
		}
		if strings.TrimSpace(act.Material) != "" {
			mat := parseMaterialString(act.Material)
			_, alive := b.sendCmd(commandChan, "pick_up", ui.ParaThrowPick{Material: mat, Number: num})
			return alive
		}
		// Pick up plumbum first, then stone
		_, alive := b.sendCmd(commandChan, "pick_up", ui.ParaThrowPick{Material: ui.Plumbum, Number: num})
		if !alive {
			return false
		}
		_, alive = b.sendCmd(commandChan, "pick_up", ui.ParaThrowPick{Material: ui.Stone, Number: num})
		return alive

	case "throw_away":
		num := act.Number
		if num <= 0 {
			num = 1
		}
		b.mu.Lock()
		mat := b.preferredMat
		b.mu.Unlock()
		if strings.TrimSpace(act.Material) != "" {
			mat = parseMaterialString(act.Material)
		}
		_, alive := b.sendCmd(commandChan, "throw_away", ui.ParaThrowPick{Material: mat, Number: num})
		return alive

	case "repair":
		lp := act.LifePoint
		if lp <= 0 {
			lp = 10
		}
		_, alive := b.sendCmd(commandChan, "repair", lp)
		return alive

	case "scan":
		dir := act.Direction
		scope := act.Scope
		if scope <= 0 {
			scope = 90
		}
		dist := act.Distance
		if dist <= 0 {
			dist = 120
		}
		_, alive := b.sendCmd(commandChan, "scan", ui.ParaScan{
			Direction: normalizeAngle(dir),
			Scope:     scope,
			Distance:  dist,
		})
		return alive

	default:
		return true
	}
}

func parseMaterialString(s string) ui.Material {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "plumbum", "lead":
		return ui.Plumbum
	default:
		return ui.Stone
	}
}

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func normalizeAngle(deg float64) float64 {
	deg = math.Mod(deg, 360.0)
	if deg < 0 {
		deg += 360.0
	}
	if deg >= 360.0 {
		deg = 0
	}
	return deg
}

func shortestAngleDiff(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360.0)
	if d > 180.0 {
		d = 360.0 - d
	}
	return d
}
