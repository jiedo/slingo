# Slingo 视觉与工程架构规范（地堡城防与古典扭力投石机）

本文档记录 `slingo` 3D（`web/bunker_model.js`、`web/catapult_model.js`、`web/viewer3d.html`）与 2D（`web/index.html`）战场渲染系统的工程设计规范，严格对齐服务端 `core/bunker.go` 与 `core/config.go` 的物理碰撞包络与坐标约定。

---

## 1. 坐标系与严格碰撞对齐约定

1. **世界坐标映射（Slingo -> Three.js）**
   - 服务端三维坐标 `(x, y, z)`（`z` 为高度）映射为 Three.js `(x, z, -y)`。
   - 偏航角 `aim_direction`（度，0° 为 `+X`，90° 为 `+Y`）映射为 `rotation.y = aim_direction * Math.PI / 180`；仰角 `aim_elevation` 映射为 `rotation.z = aim_elevation * Math.PI / 180`。
2. **外法线一致化（避免负缩放翻转法线）**
   - 围墙与城门的局部几何统一构建在局部 `X`（沿墙跨度）、局部 `Y`（高度 `[0..sy]`）、局部 `+Z`（**朝向地堡外侧**）。
   - 南墙（`midZ >= bz`）取 `rotation.y = 0`；北墙（`midZ < bz`）取 `rotation.y = Math.PI`；东墙（`midX >= bx`）取 `rotation.y = Math.PI * 0.5`；西墙（`midX < bx`）取 `rotation.y = -Math.PI * 0.5`。全程不引入负缩放，保证矩阵行列式为 `+1` 且法线贴图凹凸方向一致。
3. **碰撞包络零越界**
   - 单地堡尺寸 `84m × 84m`（`half_size = 42.0`），双地堡 `72m × 72m`（`half_size = 36.0`）；墙厚 `3.5m`、墙高 `8.5m`；四门宽 `16.0m`、高 `7.2m`、厚 `3.0m`；顶棚高 `8.8m`、厚 `2.0m`；4 根顶棚立柱 `2.5m × 2.5m × 8.8m`；内防爆隔墙与中央核心 `7.0m × 7.0m × 6.5m`。
   - 墙体或闸门被击穿（`seg.destroyed === true`）后，自动切换为通道中心高度仅 `0.12m–0.24m`、两侧残垣咬合茬口（Broken Tumbled Quoins）的低矮碎石残基，既保留真实的攻城破口视觉层次，又完全不遮挡车辆突入视线。

---

## 2. 地堡围墙的历史真实性（`web/bunker_model.js` & `web/index.html`）

参考古罗马石砌城防、中世纪切石城垣与近代棱堡（Vauban Bastion）攻城防御工程，摒弃原先的单色拉伸方块：

- **程序化切石错缝砌筑 PBR 材质（Ashlar Running-Bond Masonry）**：512×512 无缝石灰岩/花岗岩切石色泽纹理与切线空间法线贴图（含灰缝凹槽、块石凿痕微噪点、雨水流挂风化层），并通过世界空间三平面盒式 UV 投影（`applyWorldBoxUVs`）消除不同长度墙段的纹理拉伸。
- **五段式攻城护坡剖面（5-Part Escarp Cross-Section）**：
  1. **外侧斜坡护脚基座（Battered Talus Plinth）**：外倾石砌护坡，承担抵御投石直接冲击的力学扩散结构，并配锻铁十字拉结锚板（Wrought-Iron Wall-Tie Anchors）。
  2. **外侧扶壁（Counterfort Buttresses）**：按跨度自适应间距排布阶梯状压顶石扶壁。
  3. **沃邦半圆拦腰石线脚与挑出牛腿（Cordon & Machicolation Corbels）**：城墙上部设挑出石托架与连续腰线。
  4. **雉堞垛口与脊顶压顶石（Crenellated Merlons & Saddleback Coping）**：顶部开交替垛口（Embrasures）与双坡排水压顶石；墙身开内八字外窄十字射孔（Splayed Cruciform Loopholes）。
  5. **内侧巡城步道与储弹壁龛（Chemin de Ronde & Casemate Ammo Niches）**：城墙内壁设悬挑巡城走道、内护墙及拱形壁龛。
- **四角圆形火炮角堡（Corner Artillery Rondelles）**：地堡四角增设带斜坡石基、环形垛口与锥形石砌炮台顶盖的圆形角堡，将四面城垣在转角处有机咬合为完整城防体系。
- **瓮城闸门（Fortified Barbican Blast Gates）**：两侧设大块隅石门柱（Quoin Jamb Piers）与挑出过梁门楼，门扇采用包铁铆钉重型橡木门板配锻铁吊闸格栅（Portcullis Grille）及琥珀色战术警示灯。

---

## 3. 地堡要塞的专业性（`web/bunker_model.js` & `web/index.html`）

- **军工级庭院铺装（Casemate Courtyard Apron）**：重型预制混凝土板块伸缩缝、嵌入式排水篦子、对角线装甲供电管沟与中央警戒环标线。
- **立柱与防爆隔墙语义分离**：根据高度与平面比例自动识别 `baffle` 类型——`8.8m` 高的承重柱渲染为带钢护套、螺栓法兰底座与十字牛腿柱头的八角形钢筋混凝土立柱；内部低矮隔墙渲染为梯形截面防爆横墙（Sloped Blast Traverses），顶部配吊装钢环、边缘配黄黑防撞警示角钢。
- **防空塔式钢桁架装甲顶棚（Flakturm Armored Canopy）**：采用高支模木纹清水混凝土与下挂钢工字梁格构、斜面装甲挑檐，并在正中开设八角形装甲采光/检修天窗（Armored Oculus），俯视可直接观察下方反应堆核心。
- **多环法拉第笼反应堆核心（Faraday Reactor Core）**：八角承重基座、8 根环向防爆钢肋、双层反向旋转稳定环、能量导管与随血量动态变色脉动（天蓝 -> 琥珀 -> 临界赤红高频闪烁）的等离子核心；摧毁后切换为冒烟残骸态。
- **四类专业化铰接武器站（支持独立方位旋转、俯仰与开火后坐力复进）**：
  - `mortar`（重型攻城臼炮）：双驻锄液压缓冲支架、大口径加厚身管与炮口加强箍。
  - `autocannon`（双联速射机炮）：装甲炮塔壳体、侧面弹鼓箱、双平行风冷枪管与开槽制退器。
  - `interceptor`（近防拦截系统 CIWS）：多管旋转集束身管、白色圆柱跟踪雷达罩与顶部高速旋转 X 波段搜索雷达横杆。
  - `laser`（高能激光发射塔）：散热翅片组、镀金聚焦物镜环与双层（亮白内芯 + 猩红电离外晕）瞬发激光束。

---

## 4. 投石机的机械与历史真实性（`web/catapult_model.js` & `web/index.html`）

彻底移除早期混入的现代主战坦克元素（M1 推土铲、反应装甲块、车尾红色 LED 刹车灯条、光电观瞄球），按古罗马/中世纪重型扭力投石机（*Onager / Mangonel*）工程结构完整重构：

- **真实材质体系**：程序化径切陈年橡木纹理与法线贴图、手工锻铁锤纹与铆钉法线贴图、三股麻绳/牛筋绞索法线贴图、缝合牛皮缓冲垫纹理。
- **真三维镂空十辐铁箍炮车轮**：轮心抬升至精确的 `y = wheelRadius (0.68m)` 接地高度；每个车轮由橡木轮毂、铁轴套、锻铁插销（Linchpin）、10 根辐射木辐条、10 段弧形木轮辋（Felloes）与热套熟铁外胎箍合并为双材质组静态网格，滚动时辐条真实旋转。
- **榫卯橡木底盘与前向攻城盾板（Siege Mantlet）**：纵向主大梁、横向穿榫横梁与外露木销、锻铁角码包边；车首改为斜置橡木包铁攻城挡箭盾（开水平观察窥孔）与锻铁野猪吻撞角，两侧悬挂燃烧松脂火篮（Cresset Lanterns）。
- **青铜扭力簧盘与绞盘复进机构**：
  - 两侧立柱外设铸青铜扭力垫盘（*Modioli*）、棘轮齿圈与锻铁锁紧扳杆（*Epizygis*），精确咬合中间多股绞合牛筋麻绳束（Torsion Skein）。
  - 横梁后侧包裹缝合厚牛皮缓冲包（Ox-hide Arrestor Bolster），击发撞击瞬间产生真实弹性压缩形变。
  - 车尾双棘轮绞盘（Windlass Capstan）插有四根白蜡木绞杠，两条下拉复进麻绳（Haul-down Ropes）每帧动态解算连接绞盘卷筒与投臂末端锻铁吊耳，并在棘爪击发（Trigger Sear Snap）瞬间自然松弛摆动。
- **铁箍复合投臂与鹅颈脱钩皮弹袋（Sling Bridle & Pouch）**：锥形复合橡木投臂配三道热缩熟铁箍与防裂铁夹板；顶端设铁勺托与锻铁鹅颈脱钩指（Gooseneck Slip-Hook），悬挂双绳缝合牛皮弹袋（在击发摆动末端依据离心角自然甩出展开，完美契合高抛弹道物理）。
- **黄铜象限测角仪（Brass Gunner's Quadrant）**：随瞄准仰角联动的黄铜刻度弧、照准窥管（Alidade）与铅垂摆锤。

---

## 5. 性能预算

- 所有程序化 PBR 贴图与材质在模块初始化阶段一次性生成并全局复用。
- 车轮（每轮数十个木铁构件）与地堡每段城墙/城门在构造时使用静态 `BufferGeometry` 合并，大幅压缩 Draw Calls。
- 60/120 FPS 渲染主循环零 `new THREE.*` 临时对象分配，确保多机混战与双地堡攻城场景帧率稳定。
