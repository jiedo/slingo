package ibot

import (
	"sync"

	"slingo/glog"
	"slingo/ui"
)

type Slingo struct {
	command_chan chan ui.Command // must keep
	name         string          // should keep
	stop_chan    chan struct{}
	stopOnce     sync.Once
}

func New(name string) *Slingo {
	return &Slingo{
		name:      name,
		stop_chan: make(chan struct{}),
	}
}

func (self *Slingo) isStopped() bool {
	if self.stop_chan == nil {
		return false
	}
	select {
	case <-self.stop_chan:
		return true
	default:
		return false
	}
}

func (self *Slingo) sendCommand(name string, param interface{}) (interface{}, bool) {
	if self.command_chan == nil {
		glog.Errorf("AI[%s] want %s, but command channel is nil.", self.name, name)
		return nil, false
	}
	if self.isStopped() {
		return nil, false
	}

	result_chan := make(chan interface{}, 1)
	cmd := ui.Command{
		Name:        name,
		Result_chan: result_chan,
		Parameter:   param,
	}

	select {
	case self.command_chan <- cmd:
	case <-self.stop_chan:
		return nil, false
	}

	select {
	case result := <-result_chan:
		return result, true
	case <-self.stop_chan:
		return nil, false
	}
}

// force > 0: go ahead
// force = 0: free
// force < 0: go back
// 不同的调整幅度需要不同的耗时和耗能
func (self *Slingo) run(left_wheel_force float64, right_wheel_force float64) bool {
	result, ok := self.sendCommand("run", ui.ParaRun{
		Left_wheel_force:  left_wheel_force,
		Right_wheel_force: right_wheel_force,
	})
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 发射水平方向: 0 <= direction < 360
// 发射仰角: 0 <= elevation < 90
// 不同的调整幅度需要不同的耗时和耗能
func (self *Slingo) aim(direction_angle float64, elevation_angle float64) bool {
	result, ok := self.sendCommand("aim", ui.ParaAim{
		Direction: direction_angle,
		Elevation: elevation_angle,
	})
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 不同的weight/speed需要不同的耗时和耗能
func (self *Slingo) fire(speed float64) bool {
	result, ok := self.sendCommand("fire", speed)
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 不同的weight需要不同的耗时和耗能
func (self *Slingo) reload(material ui.Material) bool {
	result, ok := self.sendCommand("reload", material)
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 不同的weight需要不同的耗时和耗能
func (self *Slingo) pick_up(material ui.Material, number int) int {
	result, ok := self.sendCommand("pick_up", ui.ParaThrowPick{
		Material: material,
		Number:   number,
	})
	if !ok {
		return 0
	}
	if result_value, ok := result.(int); ok {
		return result_value
	}
	return 0
}

// 耗时1
func (self *Slingo) throw_away(material ui.Material, number int) int {
	result, ok := self.sendCommand("throw_away", ui.ParaThrowPick{
		Material: material,
		Number:   number,
	})
	if !ok {
		return 0
	}
	if result_value, ok := result.(int); ok {
		return result_value
	}
	return 0
}

// 不同的life point需要不同的耗时和耗能
func (self *Slingo) repair(life_point int) bool {
	result, ok := self.sendCommand("repair", life_point)
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 耗时1
func (self *Slingo) get_state() (energy int, life int) {
	result, ok := self.sendCommand("get_state", nil)
	if !ok {
		return
	}
	if result_value, ok := result.([2]int); ok {
		energy = result_value[0]
		life = result_value[1]
	}
	return
}

// 耗时1
// 战车中心坐标
func (self *Slingo) get_position() (pos ui.Vector) {
	result, ok := self.sendCommand("get_position", nil)
	if !ok {
		return
	}
	if result_value, ok := result.(ui.Vector); ok {
		return result_value
	}
	return
}

// 耗时1
// 向量speed
func (self *Slingo) get_speed() (speed ui.Vector) {
	result, ok := self.sendCommand("get_speed", nil)
	if !ok {
		return
	}
	if result_value, ok := result.(ui.Vector); ok {
		return result_value
	}
	return
}

// 耗时1
// 标量
func (self *Slingo) get_direction() (direction_angle float64) {
	result, ok := self.sendCommand("get_direction", nil)
	if !ok {
		return
	}
	if result_value, ok := result.(float64); ok {
		return result_value
	}
	return
}

// 耗时1
// 标量
func (self *Slingo) get_wheel_speed() (left_wheel_speed float64, right_wheel_speed float64) {
	result, ok := self.sendCommand("get_wheel_speed", nil)
	if !ok {
		return
	}
	if result_value, ok := result.([2]float64); ok {
		left_wheel_speed = result_value[0]
		right_wheel_speed = result_value[1]
	}
	return
}

// 耗时1
// 标量
func (self *Slingo) get_wheel_force() (left_wheel_force float64, right_wheel_force float64) {
	result, ok := self.sendCommand("get_wheel_force", nil)
	if !ok {
		return
	}
	if result_value, ok := result.([2]float64); ok {
		left_wheel_force = result_value[0]
		right_wheel_force = result_value[1]
	}
	return
}

// 耗时1
func (self *Slingo) get_cartridge() (n_plumbum int, n_stone int) {
	result, ok := self.sendCommand("get_cartridge", nil)
	if !ok {
		return
	}
	if result_value, ok := result.([2]int); ok {
		n_plumbum = result_value[0]
		n_stone = result_value[1]
	}
	return
}

// 耗时1
func (self *Slingo) is_loaded() (yes_or_no bool) {
	result, ok := self.sendCommand("is_loaded", nil)
	if !ok {
		return false
	}
	if result_value, ok := result.(bool); ok {
		return result_value
	}
	return false
}

// 耗时1
func (self *Slingo) get_aim() (direction_angle float64, elevation_angle float64) {
	result, ok := self.sendCommand("get_aim", nil)
	if !ok {
		return
	}
	if result_value, ok := result.([2]float64); ok {
		direction_angle = result_value[0]
		elevation_angle = result_value[1]
	}
	return
}

// 耗时随scan面积不同而不同
// direction是方位角度，scope是左右范围角度和，distance是扫描距离深度
func (self *Slingo) scan(direction float64, scope float64, distance float64) (pills []*ui.Pill, slings []*ui.Sling) {
	result, ok := self.sendCommand("scan", ui.ParaScan{
		Direction: direction,
		Scope:     scope,
		Distance:  distance,
	})
	if !ok {
		return
	}
	if result_value, ok := result.(ui.ResultScan); ok {
		pills = result_value.Pills
		slings = result_value.Slings
	}
	return
}

func (self *Slingo) Stop() {
	self.stopOnce.Do(func() {
		if self.stop_chan != nil {
			close(self.stop_chan)
		}
	})
}

func (self *Slingo) GetName() string {
	return self.name
}

var Bot *Slingo

func init() {
	Bot = New("ibot")
	Bot.Init()
}
