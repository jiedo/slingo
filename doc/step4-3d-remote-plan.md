# Step 4：Three.js 3D 观战视图与外部 AI HTTP 动态接入设计

## 1. Three.js 3D 观战/回放视图 (`web/viewer3d.html`, `GET /3d`)

* 直接复用 Step 2~3 定义的 3D `FrameSnapshot` 协议（后端零改动），同时支持 SSE 实时推流与本地 `.jsonl` 拖拽回放。
* 坐标系映射：Slingo `(x, y, z)` → Three.js `(x, z, -y)`，车身朝向 `direction` 与炮台方位 `aim_direction` 绕 `+Y` 旋转、炮管仰角 `aim_elevation` 绕 `+Z` 抬升。
* 渲染要素：3D 高斯丘陵顶点着色地形 + 网格线框、3D 投石车底座与独立炮台/炮管、石弹/铅弹球体与 3D 抛物线尾迹、碰撞扩散球体特效、左上角实时风向 HUD、`OrbitControls` 自由相机及 2D/3D 一键互切。

## 2. 外部 AI HTTP 动态接入 (`remote/adapter.go`, `cmd/remote-bot/main.go`)

* 零外部依赖，复用 `-serve` 端口暴露两个 JSON 接口：
  * `POST /api/ai/join`：`{"name": "remote-sniper"}` → 返回 `{"ok": true, "bot_id": "remote-1", "name": "remote-sniper"}`
  * `POST /api/ai/command`：`{"bot_id": "remote-1", "name": "fire", "parameter": {"speed": 24.5}}` → 同步阻塞等待 Server 完成该命令的所有 stage 后返回 `{"ok": true, "result": ...}`（对局结束返回 `{"ok": false, "game_over": true}`）
* `RemoteBot` 实现 `ui.AI` 接口，将 HTTP 请求桥接到 `Catapult.command_chan`，完全复用 `core` 既有指令调度与物理引擎。

## 3. 使用方式

```bash
# 1. 启动 3D 观战（浏览器打开 http://localhost:8080/3d 或 http://localhost:8080/）
go run ./cmd/slingo -tick=50ms -serve=:8080 -seed=42

# 2. 跨进程外部 AI 对战（终端 1 启动 Server，终端 2 启动外部 Bot）
go run ./cmd/slingo -tick=50ms -serve=:8080 -local-bots=1 -remote-bots=1
go run ./cmd/remote-bot -server=http://127.0.0.1:8080 -name=remote-sniper
```
