package sdk

import (
	"sync"

	"slingo/glog"
	"slingo/ui"
)

// BaseBot wraps the channel-based command protocol for all built-in AI strategies.
type BaseBot struct {
	commandChan chan ui.Command
	name        string
	stopChan    chan struct{}
	stopOnce    sync.Once
}

func NewBaseBot(name string) BaseBot {
	return BaseBot{
		name:     name,
		stopChan: make(chan struct{}),
	}
}

func (b *BaseBot) Bind(commandChan chan ui.Command) {
	b.commandChan = commandChan
	if b.stopChan == nil {
		b.stopChan = make(chan struct{})
	}
}

func (b *BaseBot) Init() {
	if b.stopChan == nil {
		b.stopChan = make(chan struct{})
	}
}

func (b *BaseBot) GetName() string {
	return b.name
}

func (b *BaseBot) Stop() {
	b.stopOnce.Do(func() {
		if b.stopChan != nil {
			close(b.stopChan)
		}
	})
}

func (b *BaseBot) IsStopped() bool {
	if b.stopChan == nil {
		return false
	}
	select {
	case <-b.stopChan:
		return true
	default:
		return false
	}
}

func (b *BaseBot) sendCommand(name string, param interface{}) (interface{}, bool) {
	if b.commandChan == nil {
		glog.Errorf("AI[%s] want %s, but command channel is nil.", b.name, name)
		return nil, false
	}
	if b.IsStopped() {
		return nil, false
	}

	resultChan := make(chan interface{}, 1)
	cmd := ui.Command{
		Name:        name,
		Result_chan: resultChan,
		Parameter:   param,
	}

	select {
	case b.commandChan <- cmd:
	case <-b.stopChan:
		return nil, false
	}

	select {
	case res := <-resultChan:
		return res, true
	case <-b.stopChan:
		return nil, false
	}
}

func (b *BaseBot) Run(leftWheelForce, rightWheelForce float64) bool {
	res, ok := b.sendCommand("run", ui.ParaRun{
		Left_wheel_force:  leftWheelForce,
		Right_wheel_force: rightWheelForce,
	})
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) Aim(directionAngle, elevationAngle float64) bool {
	res, ok := b.sendCommand("aim", ui.ParaAim{
		Direction: directionAngle,
		Elevation: elevationAngle,
	})
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) Fire(speed float64) bool {
	res, ok := b.sendCommand("fire", speed)
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) Reload(material ui.Material) bool {
	res, ok := b.sendCommand("reload", material)
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) PickUp(material ui.Material, number int) int {
	res, ok := b.sendCommand("pick_up", ui.ParaThrowPick{
		Material: material,
		Number:   number,
	})
	if !ok {
		return 0
	}
	v, _ := res.(int)
	return v
}

func (b *BaseBot) ThrowAway(material ui.Material, number int) int {
	res, ok := b.sendCommand("throw_away", ui.ParaThrowPick{
		Material: material,
		Number:   number,
	})
	if !ok {
		return 0
	}
	v, _ := res.(int)
	return v
}

func (b *BaseBot) Repair(lifePoint int) bool {
	res, ok := b.sendCommand("repair", lifePoint)
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) GetState() (energy int, life int) {
	res, ok := b.sendCommand("get_state", nil)
	if !ok {
		return 0, 0
	}
	if v, ok := res.([2]int); ok {
		return v[0], v[1]
	}
	return 0, 0
}

func (b *BaseBot) GetPosition() ui.Vector {
	res, ok := b.sendCommand("get_position", nil)
	if !ok {
		return ui.Vector{}
	}
	v, _ := res.(ui.Vector)
	return v
}

func (b *BaseBot) GetSpeed() ui.Vector {
	res, ok := b.sendCommand("get_speed", nil)
	if !ok {
		return ui.Vector{}
	}
	v, _ := res.(ui.Vector)
	return v
}

func (b *BaseBot) GetDirection() float64 {
	res, ok := b.sendCommand("get_direction", nil)
	if !ok {
		return 0
	}
	v, _ := res.(float64)
	return v
}

func (b *BaseBot) GetWheelSpeed() (float64, float64) {
	res, ok := b.sendCommand("get_wheel_speed", nil)
	if !ok {
		return 0, 0
	}
	if v, ok := res.([2]float64); ok {
		return v[0], v[1]
	}
	return 0, 0
}

func (b *BaseBot) GetWheelForce() (float64, float64) {
	res, ok := b.sendCommand("get_wheel_force", nil)
	if !ok {
		return 0, 0
	}
	if v, ok := res.([2]float64); ok {
		return v[0], v[1]
	}
	return 0, 0
}

func (b *BaseBot) GetCartridge() (nPlumbum int, nStone int) {
	res, ok := b.sendCommand("get_cartridge", nil)
	if !ok {
		return 0, 0
	}
	if v, ok := res.([2]int); ok {
		return v[0], v[1]
	}
	return 0, 0
}

func (b *BaseBot) IsLoaded() bool {
	res, ok := b.sendCommand("is_loaded", nil)
	if !ok {
		return false
	}
	v, _ := res.(bool)
	return v
}

func (b *BaseBot) GetAim() (float64, float64) {
	res, ok := b.sendCommand("get_aim", nil)
	if !ok {
		return 0, 0
	}
	if v, ok := res.([2]float64); ok {
		return v[0], v[1]
	}
	return 0, 0
}

func (b *BaseBot) Scan(direction, scope, distance float64) ([]*ui.Pill, []*ui.Sling) {
	pills, slings, _ := b.ScanAll(direction, scope, distance)
	return pills, slings
}

func (b *BaseBot) ScanAll(direction, scope, distance float64) ([]*ui.Pill, []*ui.Sling, []*ui.EnergyPack) {
	pills, slings, packs, _ := b.ScanFull(direction, scope, distance)
	return pills, slings, packs
}

func (b *BaseBot) ScanFull(direction, scope, distance float64) ([]*ui.Pill, []*ui.Sling, []*ui.EnergyPack, []*ui.BunkerTarget) {
	res, ok := b.sendCommand("scan", ui.ParaScan{
		Direction: direction,
		Scope:     scope,
		Distance:  distance,
	})
	if !ok {
		return nil, nil, nil, nil
	}
	if v, ok := res.(ui.ResultScan); ok {
		return v.Pills, v.Slings, v.EnergyPacks, v.Bunkers
	}
	return nil, nil, nil, nil
}
