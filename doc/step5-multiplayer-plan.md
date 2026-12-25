# Step 5: 多浏览器共享对局（Multiplayer）设计方案

## 1. 背景与目标

在此前版本中，Slingo 支持在浏览器通过键盘/手柄加入一辆 `HumanBot` 战车，但存在以下单人假设限制：
1. **劫持问题（Hijack Bug）**：`web/gamepad.js` 在 `onFrame` 中一旦发现未绑定 `playerId`，会自动绑定帧快照中第一辆存活的 `controller === "human"` 战车。当第二台电脑或第二个浏览器页面打开同一局时，会立即劫持第一个玩家的 `human-1` 战车并每 350ms 发送轮力心跳，导致双方互相抢夺同一辆车。
2. **默认命名冲突**：前端多处硬编码默认名称 `'Player-1'`，而 2D/3D 渲染层（`catapultMeshes`、`_cataMapB`、`botCardEls`）及胜负结算均以战车 `name` 作为唯一键，多玩家同名会导致模型闪烁与卡片合并。
3. **跨局座位丢失与退场残留**：点击「再来一局」（`POST /api/match/start` `{}`）会清空动态加入的玩家；点击「退出」（`POST /api/player/remove`）仅停止 `HumanBot` 协程而未销毁战场上的 `core.Catapult` 实体，留下无敌空壳阻碍 `IsGameOver()` 判定。

**设计约束**：
- **不大改 Golang 核心架构**：保留 `core` 物理引擎、单 `Ground` 仿真主循环、`Catapult` 独立 goroutine + `command_chan`/`instruction_chan` 模型、全部内置 `ui.AI` Bot 以及 `viz.Hub` SSE 广播架构不变。
- 支持局域网多台电脑浏览器、同一电脑多独立窗口/标签页同时接入同一对局（2D `/` 与 3D `/3d` 可混用），共享完全相同的地图、风场、地堡、炮弹与 AI Bot，各自独立操控自己的玩家战车。

---

## 2. 架构设计

### 2.1 浏览器会话标识（`client_id`）与防复制标签页冲突
- 每个浏览器标签页在 `sessionStorage['slingo_client_id']` 中维护独立的 `client_id`（格式 `c-<random>`），并在 `sessionStorage['slingo_player_name']` 记住本标签页的偏好昵称。
- **F5 刷新与 2D↔3D 切换**：同一标签页内刷新或跳转 `/` ↔ `/3d` 保持同一个 `client_id`，启动时通过 `GET /api/player/me?client_id=...` 自动找回并重新接管自己的战车。
- **「复制标签页」冲突检测**：由于浏览器“复制标签页（Duplicate Tab）”会克隆 `sessionStorage`，`gamepad.js` 启动时通过 `BroadcastChannel('slingo_client_claim')` 探活：若检测到已有存活标签页持有同一 `client_id`，新标签页自动重新签发全新的 `client_id`，避免同机测试时两标签页共用身份（监听 `pagehide` 关闭通道以兼容 BFCache）。

### 2.2 `player.Manager` 多座位与唯一名称分配
在不改动 `HumanBot` 与 `ui.AI` 接口的前提下，`player.Manager` 负责维护：
- **活跃战车映射**：`players map[string]*HumanBot` 与 `playerClients map[string]string`（`player_id -> client_id`）。
- **在线玩家座位表（`seats`）**：按 `client_id` 记录当前已加入且未主动点击「退出」的在线浏览器座位（含偏好昵称与 30 分钟空闲过期清理）：
  - **幂等重连**：同一 `client_id` 在战车存活期间重复请求 `/api/player/spawn` 直接返回当前存活战车，不会重复刷车。
  - **阵亡复活**：同一局内战车阵亡后点击「复活战车」，自动停用旧 `HumanBot` 并在当前战场安全点生成新战车。
  - **全局唯一战车名（Unique Name Invariant）**：`AllocateUniqueName` 对照当前局所有玩家、AI Bot 以及战场残骸名称（`Ground.CatapultNames()`）做大小写不敏感防撞：
    - 未填名称（或默认 `Player-N` 已被占用）自动分配最小可用编号：`Player-1`、`Player-2`、`Player-3`……
    - 自定义昵称重名或与 AI 同名（如两人都叫 `Ace`，或取名 `sniper`）自动追加后缀：`Ace-2`、`sniper-2`。

### 2.3 `core.Ground` 最小化辅助扩展（约 45 行）
不改动任何物理、指令执行与 AI 调度代码，仅在 `core/types.go` 与 `core/utils.go` 增加三个线程安全辅助方法：
- `EnqueueRetirePlayer(playerID string) bool`：玩家点击「退出」时入队退场请求，在仿真主循环 `ProcessPendingSpawns()` 同一安全点调用 `c.kill()` 销毁该战车并掉落弹药，防止残留不死空壳。
- `CatapultNames() []string`：读取当前场地所有战车名供中途加入/复活防重名。
- `IsPlayerAlive(playerID string) bool`：供 `/api/player/me` 与幂等加入查询战车存活状态。

### 2.4 `engine.SessionManager` 跨局保留与并发自动开局
- **再来一局（`POST /api/match/start` `{}`）**：自动读取 `playerMgr.ActiveSeats("")`，将当前所有在线浏览器的玩家座位一并编入新对局初始环形出生点，各浏览器收到新局首帧后通过 `/api/player/me` 自动绑定各自的新 `player_id`。
- **新开对局弹窗**：提交 `client_id`、`join_human`、`human_name` 与 `keep_other_humans`（默认勾选「保留其他在线玩家」），发起人可单独调整环境/AI 阵容及本人是否参战，而不会踢掉局内其他电脑上的玩家。
- **并发空闲开局互斥（`autoStartMu`）**：服务处于 `idle` 时若两台电脑同时点击「+ 加入战车」，第一台触发自动开局，第二台等待开局就绪后直接动态加入同一局（`MatchID` 相同），杜绝并发重启覆盖。

---

## 3. HTTP 接口变更汇总

| 接口 | 方法 | 请求参数 | 返回说明 |
| :--- | :--- | :--- | :--- |
| `/api/player/spawn` | `POST` | `{"client_id": "c-...", "name": "", "pos": {"x":0,"y":0}}` | 为该浏览器生成（或幂等找回）独立战车，返回 `{ok, player_id, client_id, name}` |
| `/api/player/me` | `GET` | `?client_id=c-...` | 查询当前浏览器在本局绑定的战车：`{ok, found, player: {player_id, client_id, name, active, alive}}` |
| `/api/player/input` | `POST` | 原 `InputPayload`（按各自的 `player_id` 路由） | 仅作用于该 `player_id` 对应的 `HumanBot`，互不干扰 |
| `/api/player/remove` | `POST` | `{"client_id": "c-...", "player_id": "human-1"}` | 移除该浏览器座位并在 `Ground` 上退役销毁对应战车 |
| `/api/match/start` | `POST` | 新增可选 `client_id`, `join_human`, `human_name`, `keep_other_humans` | `{}` 重开默认保留全部在线玩家座位；兼容原 `human_players` 数组 |

---

## 4. 联机使用方式

1. 在主机启动服务：
   ```bash
   ./start.sh
   ```
   终端会自动打印本机地址与局域网联机地址（例如 `<主机局域网IP>:8080/3d`）。
2. **电脑 A** 在浏览器打开本机 `/3d`（或 `/` 2D 页面），点击 **`+ 加入战车`**（可在控制台直接填写昵称，留空自动分配 `Player-1`）。
3. **电脑 B**（或本机另一个独立浏览器窗口）在浏览器访问 `<主机局域网IP>:8080/3d`，点击 **`+ 加入战车`**（留空自动分配 `Player-2`）。
4. 两个页面共享同一战场与全部 AI Bot，各自通过自己的键盘/鼠标/手柄独立驾驶和瞄准射击，侧边栏以 `🎮 战车名 [我]` 区分本人与其他真人玩家。
