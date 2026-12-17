# Slingo 实施记录 (Walkthrough)

## 一、Go Modules 迁移（Commit `450add7`）

* 新增 `go.mod`（`module slingo`, `go 1.26`），移除旧版 GOPATH `src/` 目录，迁移为 `cmd/slingo/`、`core/`、`ui/`、`ai/ibot/`、`glog/`，并统一更新所有内部 import 路径。

---

## 二、Step 1：核心基础修复与最小物理/战斗闭环（Commit `8e839ce`）

* 严格遵循 `README.md` 规则，不破坏 `ui/ui.go` 接口。
* 新增 `core/config.go`、`core/physics.go`，修复既有 bug（角度转弧度、`scan` 切片 `nil` 前缀、多 stage 重复执行、`reload`/`throw_away` 切片删除错位）。
* 实现双轮差速动力学（车身转向时炮台独立不变）、3D 抛物线弹道、完整石弹/铅弹碰撞与动能伤害、能量消耗与自动恢复、扇形扫描过滤、每周期随机指令调度与双机对战（`ibot-alpha` vs `ibot-beta`）。
* 验证：`go build ./...`、`go vet`、`go run -race` 零竞态完整跑通。

---

## 三、Step 2：帧快照协议 + 2D Canvas Web 观战/回放器（Commit `298657f`）

* 新增 `core/snapshot.go`，定义 3D 兼容 `FrameSnapshot` 与事件采集（`fire`/`hit`/`shatter`/`bounce`/`destroy`/`scan`）。
* 新增 `viz/server.go`（`Recorder` + HTTP/SSE `Hub`）与 `web/embed.go`、`web/index.html`（默认纯 2D 正交俯视）。
* `cmd/slingo/main.go` 集成 `-record` 与 `-serve` 参数。
* 验证：`go build ./...`、`go vet`、`go run -race -record` 录制完整 JSONL 与 `-serve` 启动/优雅退出均通过。

---

## 四、Step 3：3D 起伏地形、可变地面摩擦与动态风场（Commit `9e1fa04`）

* 新增 `core/terrain.go`，实现基于 `-seed` 的确定性 3D 高斯丘陵高度场（解析坡度 `SlopeAt`）与空间可变摩擦场 `FrictionAt`。
* 升级 `core/physics.go`、`core/instruction.go`、`core/utils.go`：接入坡道重力加减速、局部摩擦阻尼、战车与弹药实时贴合地形海拔 `Z`、炮弹山丘地形遮挡落地，以及每 tick 平滑演化的动态风场（`AirDrag = 0.02`）。
* 升级 `core/snapshot.go`、`web/index.html`、`cmd/slingo/main.go`：首帧附带 `41×41` 地形采样网格、每帧附带 `wind`；2D 视图新增离屏缓存的地形高度等高线底图与左上角实时风向罗盘；CLI 新增 `-terrain=hills|flat` 与 `-wind=true|false`。
* 验证：`go build ./...`、`go vet`、`go run -race -terrain=hills -wind=true -record`（194 帧完整录制与胜负结算）及 `-terrain=flat -wind=false` 回归测试均通过。

---

## 五、Step 4：Three.js 3D 观战视图与外部 AI HTTP 动态接入（Commit `dabdd73`）

* 新增 `web/viewer3d.html`（含 3D 战车名字标签），在 `web/embed.go`、`viz/server.go`、`web/index.html` 中打通 `/3d` 路由与 2D/3D 一键切换。
* 新增 `remote/adapter.go`（`POST /api/ai/join` 与 `POST /api/ai/command`）与独立进程示例客户端 `cmd/remote-bot/main.go`。

---

## 六、多风格高智能内置 AI 策略体系与自由选将

* 新增 `ai/sdk/base.go` 与 `ai/sdk/tactics.go`：提供公共 AI SDK、3D 含高差抛物线与空气阻力补偿解算、迭代运动提前量预判、来袭炮弹威胁预警、双轮差速导航及节能拾弹 `ForageGroundAmmo`。
* 新增 `ai/bots/` 工厂注册表与 5 种风格迥异的新 AI：`sniper`、`brawler`、`dodger`、`interceptor`、`scavenger`（连同经典 `ibot` 共 6 种可选）。
* 升级 `core/utils.go`（`New_catapult_at` 多机圆环均匀出生点）与 `cmd/slingo/main.go`（新增 `-bots` 与 `-list-bots` 选将参数，并在场上散布中立弹药）。
* 验证：`go build ./...`、`go vet`、`-list-bots` 与 5 机全明星混战 `go run -race` 均零错误零竞态通过。
