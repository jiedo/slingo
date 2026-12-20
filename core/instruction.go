package core

import (
	"math"

	"slingo/glog"
	"slingo/ui"
)

func clampFloat(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func clampInt(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

// shortestAngleDiff returns the smallest angular difference in degrees in [0, 180].
func shortestAngleDiff(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360.0)
	if d > 180.0 {
		d = 360.0 - d
	}
	return d
}

// calcCommandTicks estimates how many simulation ticks a command should take.
func (self *Catapult) calcCommandTicks(cmd ui.Command) int {
	self.mu.RLock()
	curLeft := self.left_wheel_force
	curRight := self.right_wheel_force
	curAimDir := self.aim_direction
	curAimElev := self.aim_elevation
	loadedBall := self.load_slot
	self.mu.RUnlock()

	switch cmd.Name {
	case "run":
		if para, ok := cmd.Parameter.(ui.ParaRun); ok {
			delta := math.Abs(para.Left_wheel_force-curLeft) + math.Abs(para.Right_wheel_force-curRight)
			return clampInt(1+int(delta/250.0), 1, 2)
		}
		return 1
	case "aim":
		if para, ok := cmd.Parameter.(ui.ParaAim); ok {
			delta := shortestAngleDiff(curAimDir, para.Direction) + math.Abs(para.Elevation-curAimElev)
			return clampInt(1+int(delta/45.0), 1, 4)
		}
		return 1
	case "fire":
		if loadedBall != nil {
			return clampInt(loadedBall.weight/10, 1, 3)
		}
		return 1
	case "reload":
		if mat, ok := cmd.Parameter.(ui.Material); ok {
			w, _, _ := BallSpec(mat)
			return clampInt(w/10, 1, 3)
		}
		return 1
	case "pick_up":
		if para, ok := cmd.Parameter.(ui.ParaThrowPick); ok {
			w, _, _ := BallSpec(para.Material)
			return clampInt((w*para.Number)/20, 1, 4)
		}
		return 1
	case "repair":
		if !self.getGround().repairEnabled {
			return 1
		}
		if lp, ok := cmd.Parameter.(int); ok {
			return clampInt(1+lp/10, 1, 5)
		}
		return 1
	case "scan":
		if para, ok := cmd.Parameter.(ui.ParaScan); ok {
			area := para.Scope * para.Distance
			return clampInt(1+int(area/6000.0), 1, 3)
		}
		return 1
	default:
		return 1
	}
}

// 拆解命令到指令, 每个bot启动一个, 并持续运行
func (self *Catapult) interprete() {
	for {
		var cmd ui.Command
		select {
		case <-self.done_chan:
			return
		case cmd = <-self.command_chan:
		}

		ticks := self.calcCommandTicks(cmd)
		for stage := ticks - 1; stage >= 0; stage-- {
			inst := Instruction{
				name:        cmd.Name,
				result_chan: cmd.Result_chan,
				stage:       stage,
				parameter:   cmd.Parameter,
			}
			select {
			case <-self.done_chan:
				return
			case self.instruction_chan <- inst:
			}
		}
	}
}

// 执行单条指令, 每个bot每周期运行一次
func (self *Catapult) execute(instruction Instruction) {
	// Multi-tick instructions only take effect on their final stage (stage == 0).
	if instruction.stage > 0 {
		return
	}

	instruction.result = nil
	if self.IsAlive() {
		switch instruction.name {
		case "run":
			if para, ok := instruction.parameter.(ui.ParaRun); ok {
				instruction.result = self.run(
					para.Left_wheel_force,
					para.Right_wheel_force)
			}
		case "aim":
			if para, ok := instruction.parameter.(ui.ParaAim); ok {
				instruction.result = self.aim(
					para.Direction,
					para.Elevation)
			}
		case "fire":
			if para, ok := instruction.parameter.(float64); ok {
				instruction.result = self.fire(para)
			}
		case "reload":
			if para, ok := instruction.parameter.(ui.Material); ok {
				instruction.result = self.reload(para)
			}
		case "pick_up":
			if para, ok := instruction.parameter.(ui.ParaThrowPick); ok {
				instruction.result = self.pick_up(
					para.Material,
					para.Number)
			}
		case "throw_away":
			if para, ok := instruction.parameter.(ui.ParaThrowPick); ok {
				instruction.result = self.throw_away(
					para.Material,
					para.Number)
			}
		case "repair":
			if para, ok := instruction.parameter.(int); ok {
				instruction.result = self.repair(para)
			}
		case "get_state":
			energy, life := self.get_state()
			instruction.result = [2]int{energy, life}
		case "get_position":
			pos := self.get_position()
			instruction.result = pos
		case "get_speed":
			speed := self.get_speed()
			instruction.result = speed
		case "get_direction":
			direction_angle := self.get_direction()
			instruction.result = direction_angle
		case "get_wheel_speed":
			left_wheel_speed, right_wheel_speed := self.get_wheel_speed()
			instruction.result = [2]float64{left_wheel_speed, right_wheel_speed}
		case "get_wheel_force":
			left_wheel_force, right_wheel_force := self.get_wheel_force()
			instruction.result = [2]float64{left_wheel_force, right_wheel_force}
		case "get_cartridge":
			n_plumbum, n_stone := self.get_cartridge()
			instruction.result = [2]int{n_plumbum, n_stone}
		case "is_loaded":
			yes_or_no := self.is_loaded()
			instruction.result = yes_or_no
		case "get_aim":
			direction_angle, elevation_angle := self.get_aim()
			instruction.result = [2]float64{direction_angle, elevation_angle}
		case "scan":
			if para, ok := instruction.parameter.(ui.ParaScan); ok {
				balls, catapults, packs, ammoPacks, bunkerTargets := self.scan(
					para.Direction,
					para.Scope,
					para.Distance)

				ui_pills := make([]*ui.Pill, 0, len(balls))
				for _, ball := range balls {
					ui_pills = append(ui_pills, &ui.Pill{
						Material:   ball.material,
						Weight:     ball.weight,
						Size:       ball.size,
						Pos:        ball.pos,
						Speed:      ball.speed,
						Is_carried: ball.is_carried,
					})
				}

				ui_slings := make([]*ui.Sling, 0, len(catapults))
				for _, catapult := range catapults {
					catapult.mu.RLock()
					ui_slings = append(ui_slings, &ui.Sling{
						Life:              catapult.life,
						Energy:            catapult.energy,
						Weight:            catapult.TotalWeight(),
						Direction:         catapult.direction,
						Pos:               catapult.pos,
						Left_wheel_speed:  catapult.left_wheel_speed,
						Right_wheel_speed: catapult.right_wheel_speed,
						Left_wheel_force:  catapult.left_wheel_force,
						Right_wheel_force: catapult.right_wheel_force,
						Aim_direction:     catapult.aim_direction,
						Aim_elevation:     catapult.aim_elevation,
						Capacity_energy:   catapult.capacity_energy,
						Capacity_weight:   catapult.capacity_weight,
						Capacity_size:     catapult.capacity_size,
					})
					catapult.mu.RUnlock()
				}
				ui_packs := make([]*ui.EnergyPack, 0, len(packs))
				for _, pack := range packs {
					ui_packs = append(ui_packs, &ui.EnergyPack{
						Pos:    pack.pos,
						Amount: pack.amount,
					})
				}
				ui_ammo_packs := make([]*ui.AmmoPack, 0, len(ammoPacks))
				for _, pack := range ammoPacks {
					ui_ammo_packs = append(ui_ammo_packs, &ui.AmmoPack{
						Pos: pack.pos,
					})
				}
				instruction.result = ui.ResultScan{
					Pills:       ui_pills,
					Slings:      ui_slings,
					EnergyPacks: ui_packs,
					AmmoPacks:   ui_ammo_packs,
					Bunkers:     bunkerTargets,
				}
			}
		}
	}

	if instruction.result_chan != nil {
		select {
		case instruction.result_chan <- instruction.result:
		case <-self.done_chan:
		}
	}
}

// speed > 0: go ahead
// speed = 0: stop
// speed < 0: go back
func (self *Catapult) run_speed(left_wheel_speed float64, right_wheel_speed float64) bool {
	return false
}

// force > 0: go ahead
// force = 0: free
// force < 0: go back
// 不同的调整幅度需要不同的耗时和耗能
func (self *Catapult) run(left_wheel_force float64, right_wheel_force float64) bool {
	self.mu.Lock()
	defer self.mu.Unlock()

	left := clampFloat(left_wheel_force, -MaxWheelForce, MaxWheelForce)
	right := clampFloat(right_wheel_force, -MaxWheelForce, MaxWheelForce)

	delta := math.Abs(left-self.left_wheel_force) + math.Abs(right-self.right_wheel_force)
	cost := int(math.Floor(delta * 0.005))
	if self.energy < cost {
		return false
	}

	self.energy -= cost
	self.left_wheel_force = left
	self.right_wheel_force = right
	return true
}

// 发射水平方向: 0 <= direction < 360
// 发射仰角: 0 <= elevation < 90
// 不同的调整幅度需要不同的耗时和耗能
func (self *Catapult) aim(direction_angle float64, elevation_angle float64) bool {
	if direction_angle >= 360 || direction_angle < 0 {
		return false
	}
	if elevation_angle >= 90 || elevation_angle < 0 {
		return false
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	delta := shortestAngleDiff(self.aim_direction, direction_angle) + math.Abs(elevation_angle-self.aim_elevation)
	cost := int(math.Ceil(delta * AimEnergyPerDeg))
	if self.energy < cost {
		return false
	}

	self.energy -= cost
	self.aim_direction = direction_angle
	self.aim_elevation = elevation_angle
	if self.turretLocked {
		if shortestAngleDiff(self.direction, direction_angle) > 0.1 {
			self.aimOverrideTicks = 4
		} else {
			self.aim_direction = self.direction
			self.aimOverrideTicks = 0
		}
	}
	return true
}

// 不同的weight/speed需要不同的耗时和耗能
func (self *Catapult) fire(speed float64) bool {
	if speed <= 0 {
		return false
	}
	if speed > MaxFireSpeed {
		speed = MaxFireSpeed
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	if self.load_slot == nil {
		return false
	}

	ball := self.load_slot
	cost := int(math.Ceil(float64(ball.weight) * speed * FireEnergyScale))
	if self.energy < cost {
		return false
	}
	self.energy -= cost

	muzzleH := self.collisionProfile.MuzzleHeight
	if muzzleH <= 0 {
		muzzleH = MuzzleHeight
	}
	ball.pos = ui.Vector{
		X: self.pos.X,
		Y: self.pos.Y,
		Z: self.pos.Z + muzzleH,
	}
	ball.prevPos = ball.pos

	dirRad := self.aim_direction * math.Pi / 180.0
	elevRad := self.aim_elevation * math.Pi / 180.0
	cosd := math.Cos(dirRad)
	sind := math.Sin(dirRad)
	cose := math.Cos(elevRad)
	sine := math.Sin(elevRad)

	ball.speed = ui.Vector{
		X: speed * cose * cosd,
		Y: speed * cose * sind,
		Z: speed * sine,
	}

	ball.is_carried = false
	ball.in_flight = true
	ball.rolling = false
	ball.bounces = 0
	ball.owner = self
	ball.graceTicks = FireSelfGraceTicks
	self.load_slot = nil
	if self.turretLocked {
		self.aimOverrideTicks = 0
	}

	g := self.getGround()
	glog.Infof("[tick %d] %s fired (mat=%d, speed=%.1f, dir=%.1f, elev=%.1f, energy=%d)",
		g.tick, self.name, ball.material, speed, self.aim_direction, self.aim_elevation, self.energy)
	g.recordEvent(FrameEvent{
		Type:      "fire",
		Actor:     self.name,
		Pos:       toVec3(ball.pos),
		Direction: self.aim_direction,
		Detail:    materialName(ball.material),
	})
	return true
}

func (self *Catapult) getGround() *Ground {
	if self.ground != nil {
		return self.ground
	}
	return &G_battle_ground
}

// 不同的weight需要不同的耗时和耗能
func (self *Catapult) reload(material ui.Material) bool {
	self.mu.Lock()
	defer self.mu.Unlock()

	if self.load_slot != nil {
		return true
	}

	for i, ball := range self.balls {
		if ball != nil && !ball.destroyed && ball.material == material && ball.is_carried {
			cost := int(math.Ceil(float64(ball.weight) * ReloadEnergyPerWeight))
			if self.energy < cost {
				return false
			}
			self.energy -= cost
			self.load_slot = ball
			self.balls = append(self.balls[:i], self.balls[i+1:]...)
			return true
		}
	}
	return false
}

// 不同的weight需要不同的耗时和耗能
// return number of picked up
func (self *Catapult) pick_up(material ui.Material, number int) int {
	if number <= 0 {
		return 0
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	picked := 0
	for _, ball := range self.getGround().balls {
		if picked >= number {
			break
		}
		if ball == nil || ball.destroyed || ball.is_carried || ball.in_flight {
			continue
		}
		if ball.material != material {
			continue
		}
		dx := ball.pos.X - self.pos.X
		dy := ball.pos.Y - self.pos.Y
		if math.Hypot(dx, dy) > PickUpRadius {
			continue
		}
		if self.UsedWeight()+ball.weight > self.capacity_weight {
			continue
		}
		if self.UsedSize()+ball.size > self.capacity_size {
			continue
		}
		cost := int(math.Ceil(float64(ball.weight) * PickUpEnergyPerWeight))
		if self.energy < cost {
			break
		}

		self.energy -= cost
		clearBunkerBallFlags(ball)
		ball.is_carried = true
		ball.in_flight = false
		ball.rolling = false
		ball.bounces = 0
		ball.speed = ui.Vector{}
		ball.pos = self.pos
		self.balls = append(self.balls, ball)
		picked++
	}
	return picked
}

// 耗时1
// number 可能多于已有的同类material ball数目
// return: number of thrown
func (self *Catapult) throw_away(material ui.Material, number int) int {
	if number <= 0 {
		return 0
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	thrown := 0
	remaining := self.balls[:0]
	for _, ball := range self.balls {
		if thrown < number && ball != nil && !ball.destroyed && ball.material == material && ball.is_carried {
			ball.is_carried = false
			ball.in_flight = false
			ball.rolling = false
			ball.bounces = 0
			ball.speed = ui.Vector{}
			ball.pos = ui.Vector{X: self.pos.X, Y: self.pos.Y, Z: self.getGround().HeightAt(self.pos.X, self.pos.Y)}
			thrown++
			continue
		}
		remaining = append(remaining, ball)
	}
	self.balls = remaining
	return thrown
}

// 不同的life point需要不同的耗时和耗能
func (self *Catapult) repair(life_point int) bool {
	if life_point <= 0 {
		return false
	}

	g := self.getGround()
	if !g.repairEnabled {
		return false
	}
	costPerLife := g.repairEnergyPerLife
	if costPerLife <= 0 {
		costPerLife = RepairEnergyPerLife
	}

	self.mu.Lock()
	defer self.mu.Unlock()

	if !self.alive || self.life >= self.max_life {
		return false
	}
	actual := life_point
	if self.life+actual > self.max_life {
		actual = self.max_life - self.life
	}
	cost := actual * costPerLife
	if self.energy < cost {
		return false
	}
	self.energy -= cost
	self.life += actual
	return true
}

// 耗时1
func (self *Catapult) get_state() (energy int, life int) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.energy, self.life
}

// 耗时1
// 战车中心坐标
func (self *Catapult) get_position() (pos ui.Vector) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.pos
}

// 耗时1
// 向量speed
func (self *Catapult) get_speed() (speed ui.Vector) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return ui.Vector{
		X: (self.left_wheel_speed.X + self.right_wheel_speed.X) / 2,
		Y: (self.left_wheel_speed.Y + self.right_wheel_speed.Y) / 2,
		Z: (self.left_wheel_speed.Z + self.right_wheel_speed.Z) / 2,
	}
}

// 耗时1
// 标量
func (self *Catapult) get_direction() (direction_angle float64) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.direction
}

// 耗时1
// 标量
func (self *Catapult) get_wheel_speed() (left_wheel_speed float64, right_wheel_speed float64) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.left_speed_scalar, self.right_speed_scalar
}

// 耗时1
// 标量
func (self *Catapult) get_wheel_force() (left_wheel_force float64, right_wheel_force float64) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.left_wheel_force, self.right_wheel_force
}

// 耗时1
func (self *Catapult) get_cartridge() (n_plumbum int, n_stone int) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	for _, ball := range self.balls {
		if ball == nil || ball.destroyed {
			continue
		}
		if ball.material == ui.Plumbum {
			n_plumbum++
		} else if ball.material == ui.Stone {
			n_stone++
		}
	}
	return
}

// 耗时1
func (self *Catapult) is_loaded() (yes_or_no bool) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.load_slot != nil
}

// 耗时1
func (self *Catapult) get_aim() (direction_angle float64, elevation_angle float64) {
	self.mu.RLock()
	defer self.mu.RUnlock()
	return self.aim_direction, self.aim_elevation
}

// 耗时随scan面积不同而不同
// direction是方位角度，scope是左右范围角度和，distance是扫描距离深度
func (self *Catapult) scan(direction float64, scope float64, distance float64) ([]*Ball, []*Catapult, []*EnergyPack, []*AmmoPack, []*ui.BunkerTarget) {
	self.mu.Lock()
	if self.energy < ScanEnergyBase {
		self.mu.Unlock()
		return nil, nil, nil, nil, nil
	}
	self.energy -= ScanEnergyBase
	origin := self.pos
	actorName := self.name
	self.mu.Unlock()

	g := self.getGround()
	g.recordEvent(FrameEvent{
		Type:      "scan",
		Actor:     actorName,
		Pos:       toVec3(origin),
		Direction: normalizeAngle(direction),
		Scope:     scope,
		Distance:  distance,
	})

	return g.scan(self, origin, direction, scope, distance)
}
