# Step 2：帧快照协议与 2D Canvas Web 观战/回放器设计

## 1. 目标

在保持 `README.md` 需求与 Step 1 物理引擎逻辑不变的前提下，落地“仿真与渲染彻底解耦”的可视化架构：
1. 在 `core/` 中定义面向未来的 **3D 兼容帧快照协议（`FrameSnapshot`）**；
2. 提供零外部依赖的 Go 内置观战/回放服务（`viz/server.go`，HTTP + SSE + `.jsonl` 录制）；
3. 提供轻量单页 **2D Canvas Web 观战/回放器**（`web/index.html`，默认纯 2D 正交俯视，支持实时观战与离线 `.jsonl` 回放）。

## 2. 帧快照协议 (`core/snapshot.go`)

每 tick 导出一行 JSON（`FrameSnapshot`）：
* **战场元数据**：`tick`, `tick_dt`, `arena_half_size`, `game_over`, `winner`
* **战车列表（`catapults`）**：`name`, `alive`, `life`, `max_life`, `energy`, `capacity_energy`, `pos(x,y,z)`, `speed(x,y,z)`, `direction`, `aim_direction`, `aim_elevation`, `radius`, `stone_count`, `plumbum_count`, `loaded`
* **场上炮弹（`balls`）**：`id`, `material` (`"stone"`/`"plumbum"`), `in_flight`, `pos(x,y,z)`, `speed(x,y,z)`, `radius`（仅包含未销毁且未被携带的炮弹）
* **本帧事件（`events`）**：`fire`, `hit`, `shatter`, `bounce`, `destroy`, `scan`

## 3. 服务与接口 (`viz/server.go`, `web/embed.go`)

* `GET /`：返回内嵌的 `web/index.html`
* `GET /api/events`：SSE 实时流（连接后先补发历史帧，再持续推送新帧）
* `GET /api/replay`：返回本局完整 `.jsonl` 战报数据

## 4. 2D 观战/回放器特性 (`web/index.html`)

* 默认严格 2D 正交俯视图（可选勾选「高度投影」切换 2.5D 伪斜视高度偏移）。
* 渲染战场坐标网格、战车车身朝向、独立炮台炮管方向、血量/能量条、石弹/铅弹区分、飞行尾迹、扫描扇区与命中/粉碎/弹射特效。
* 支持播放/暂停、单步（左右方向键）、倍速（`0.25x` ~ `4x`）、时间轴拖动、LIVE 跳转、拖拽加载本地 `.jsonl` 文件及一键导出战报。

## 5. 运行方式

```bash
# 实时观战 + 赛后回放（浏览器访问 http://localhost:8080）
go run ./cmd/slingo -tick=50ms -serve=:8080

# 高速跑完并录制战报
go run ./cmd/slingo -tick=0 -record=battle.jsonl
```
