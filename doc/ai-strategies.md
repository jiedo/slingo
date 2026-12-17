# 内置 AI 策略体系与选将指南

## 1. 公共 SDK 与 3D 战术数学库 (`ai/sdk/`)

* `ai/sdk/base.go`：`BaseBot` 封装全部 17 个命令接口与防死锁退出机制。
* `ai/sdk/tactics.go`：
  * `SolveBallistic3D`：含 3D 高度差与一阶空气阻力补偿的抛物线初速解算。
  * `SolveLeadShot`：2 轮迭代运动提前量预判，提升对移动目标的命中率。
  * `PredictImpact` / `FindIncomingThreat`：空中来弹落点外推与来袭威胁预警。
  * `SteerTowards`：双轮差速转向与弧线导航控制器。
  * `ForageGroundAmmo`：节能巡航寻弹与自动拾取地面完好弹药。

## 2. 可选内置 AI 一览 (`ai/bots/`)

| 名称 | 定位 | 核心策略 |
| :--- | :--- | :--- |
| `sniper` | 精准狙击手 | 优先铅弹，3D 高差 + 提前量预判，保持 42~78m 中远距拉扯 |
| `brawler` | 重装突击手 | 主动差速贴脸冲锋，近距切换 24° 低仰角高速平射压制 |
| `dodger` | 闪避游侠 | 预警来袭炮弹并垂直侧移闪避，S 型走位游击反击 |
| `interceptor` | 防空拦截手 | 监测空中高威胁来弹，尝试装填石弹空中拦截，间隙反击 |
| `scavenger` | 拾荒续航流 | 弹药 ≤ 3 时主动导航拾取场上完好弹药，持久消耗 |
| `ibot` | 经典基准 | 保留原始基础策略，适合作为强度对照 |

## 3. 命令行选将示例

```bash
# 查看全部内置 AI 列表
go run ./cmd/slingo -list-bots

# 1v1 指定对决（3D 观战）
go run ./cmd/slingo -tick=50ms -serve=:8080 -seed=42 -bots=sniper,dodger

# 5 机全明星大混战
go run ./cmd/slingo -tick=50ms -serve=:8080 -seed=42 -bots=sniper,brawler,dodger,interceptor,scavenger

# 同类镜像对决（自动编号 sniper-1, sniper-2）
go run ./cmd/slingo -tick=50ms -serve=:8080 -bots=sniper,sniper
```
