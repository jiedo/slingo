# Step 3：3D 起伏地形、可变地面摩擦与动态风场设计

## 1. 目标

落实 `README.md` 的完整战场环境需求：
* **3D 起伏地面**：确定性高斯丘陵高度场（可由 `-seed` 复现），支持 `-terrain=hills|flat`。
* **可变地面摩擦系数**：空间变化摩擦斑块（`[0.10, 0.75]`，涵盖湿滑区、标准地面与高摩擦泥沙区）。
* **动态风场与空气阻力**：风向和风力随 tick 平滑连续漂移，结合 `AirDrag = 0.02` 对飞行炮弹产生侧风偏移和顺/逆风射程变化，支持 `-wind=true|false`。

## 2. 核心实现

* `core/terrain.go`：`Terrain` 提供解析可微的 `HeightAt(x, y)`、`SlopeAt(x, y)`、`FrictionAt(x, y)` 与 `SampleGrid()`。
* `core/physics.go`：
  * 战车动力学叠加坡道重力分量（上坡减速、下坡加速）、局部摩擦阻尼，并实时更新战车与携带弹药海拔 `Z`；
  * 炮弹落地判定升级为 `ball.pos.Z <= HeightAt(x, y)`（支持山丘地形遮挡）；
  * `updateWind()` 每 tick 平滑演化风速与风向。
* `core/snapshot.go`：`FrameSnapshot` 每帧携带 `wind`，并在首帧（`tick == 0`）一次性附带 `41×41` 地形采样网格 `terrain`。
* `web/index.html`：新增离屏缓存的地形高度色阶/等高线底图（「地形高度」开关默认开启）、左上角实时风向风力罗盘，以及战车卡片海拔 `z` 显示。
