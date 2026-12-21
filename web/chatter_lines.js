// Slingo Battlefield Radio: Tank Personas & Rich Bilingual (EN / ZH) Voice Corpus.
// English lines span from easy everyday phrases to medium conversational banter.
// Pure data module (shared with cmd/gen-voices via DATA_START / DATA_END markers).
(function (global) {
  'use strict';

  const DATA = /*DATA_START*/{
    "voices": {
      "sniper": {
        "label": "隐蔽狙击手",
        "enLabel": "Sniper",
        "tag": "SNIPER",
        "color": "#38bdf8",
        "pitch": 0.96,
        "speaker": "zh_male_ruyayichen_uranus_bigtts",
        "enSpeaker": "en_male_tim_uranus_bigtts",
        "speechRate": -12,
        "enSpeechRate": -15
      },
      "brawler": {
        "label": "重装突击手",
        "enLabel": "Brawler",
        "tag": "BRAWLER",
        "color": "#f97316",
        "pitch": 0.92,
        "speaker": "zh_male_dayi_uranus_bigtts",
        "enSpeaker": "zh_male_dayi_uranus_bigtts",
        "speechRate": -2,
        "enSpeechRate": -8
      },
      "dodger": {
        "label": "闪避游侠",
        "enLabel": "Dodger",
        "tag": "DODGER",
        "color": "#a855f7",
        "pitch": 1.0,
        "speaker": "zh_male_huolixiaoge_uranus_bigtts",
        "enSpeaker": "zh_male_shaonianzixin_uranus_bigtts",
        "speechRate": 0,
        "enSpeechRate": -6
      },
      "interceptor": {
        "label": "防空堡垒",
        "enLabel": "Interceptor",
        "tag": "INTERCEPTOR",
        "color": "#22d3ee",
        "pitch": 0.98,
        "speaker": "zh_female_shuangkuaisisi_uranus_bigtts",
        "enSpeaker": "en_female_dacey_uranus_bigtts",
        "speechRate": -5,
        "enSpeechRate": -12
      },
      "scavenger": {
        "label": "拾荒续航者",
        "enLabel": "Scavenger",
        "tag": "SCAVENGER",
        "color": "#facc15",
        "pitch": 1.0,
        "speaker": "zh_male_taocheng_uranus_bigtts",
        "enSpeaker": "en_female_stokie_uranus_bigtts",
        "speechRate": -2,
        "enSpeechRate": -10
      },
      "survivor": {
        "label": "终局生存者",
        "enLabel": "Survivor",
        "tag": "SURVIVOR",
        "color": "#4ade80",
        "pitch": 0.96,
        "speaker": "zh_female_cancan_uranus_bigtts",
        "enSpeaker": "zh_female_cancan_uranus_bigtts",
        "speechRate": -12,
        "enSpeechRate": -16
      },
      "ibot": {
        "label": "基准实习生",
        "enLabel": "iBot",
        "tag": "IBOT",
        "color": "#94a3b8",
        "pitch": 0.95,
        "speaker": "zh_male_m191_uranus_bigtts",
        "enSpeaker": "zh_male_m191_uranus_bigtts",
        "speechRate": -15,
        "enSpeechRate": -18
      },
      "remote": {
        "label": "外来黑盒",
        "enLabel": "Remote",
        "tag": "REMOTE",
        "color": "#f43f5e",
        "pitch": 0.98,
        "speaker": "zh_female_vv_uranus_bigtts",
        "enSpeaker": "zh_female_vv_uranus_bigtts",
        "speechRate": -5,
        "enSpeechRate": -12
      },
      "bunker": {
        "label": "地堡防卫系统",
        "enLabel": "Citadel PA",
        "tag": "BUNKER",
        "color": "#ef4444",
        "pitch": 1.04,
        "speaker": "zh_male_m191_uranus_bigtts",
        "enSpeaker": "en_male_tim_uranus_bigtts",
        "speechRate": 12,
        "enSpeechRate": 10
      }
    },
    "lines": {
      "sniper": {
        "fire": [
          "风偏修正完毕，请查收。",
          "三百米抛物线，已寄出。",
          "角度完美，发射。",
          "提前量算好了，看你往哪儿跑。",
          "这一炮，送给远处的老朋友。"
        ],
        "hit": [
          "教科书级弹道，不谢。",
          "正中目标，数学从不骗人。",
          "漂亮，一发入魂。",
          "我就知道，这个角度稳中。"
        ],
        "hurt": [
          "谁暴露了我的狙击点？",
          "别打扰我算微积分！",
          "哎哟，居然被摸到位置了。",
          "距离太近了，不讲武德！"
        ],
        "lowhp": [
          "装甲告急，申请换个高地。",
          "血量见底，先拉远距离再说。",
          "看来得找个掩体喘口气了。"
        ],
        "lava": [
          "谁把热源放狙击点底下的？",
          "退后！脚下这片岩浆太碍事了。"
        ],
        "death": [
          "我的弹道公式……不可能有错……",
          "今天这风，绝对不讲科学……",
          "距离没拉开，失策了……"
        ],
        "victory": [
          "优雅的远程艺术，收工。",
          "从头到尾，全在我的计算之中。"
        ],
        "taunt": [
          "站好别动，让我测个风速。",
          "跑这么快干嘛，我瞄得眼都花了。",
          "风向变了，不过你还是躲不掉。",
          "远处风景不错，适合打靶。"
        ]
      },
      "brawler": {
        "fire": [
          "吃我一记贴脸铅弹！",
          "别躲了，正面硬刚！",
          "看炮！直接砸你脸上！",
          "近距离平射，躲得掉算你赢！",
          "火力全开，冲啊！"
        ],
        "hit": [
          "轰碎它！这才叫火力！",
          "听见铁皮凹进去的声音没？",
          "爽！正面一炮就是带劲！",
          "再吃我一发重的！"
        ],
        "hurt": [
          "这点擦伤，连漆都没掉！",
          "就这力道？挠痒痒呢！",
          "好小子，有胆量再来一炮！",
          "越打我越兴奋，冲过去了！"
        ],
        "lowhp": [
          "老子还能再撞三个！",
          "血不多了？那就换命吧！",
          "先退两步修一下，马上回来揍你。"
        ],
        "lava": [
          "烫烫烫！履带要烤化了！",
          "岩浆滚开，别挡我冲锋的路！"
        ],
        "death": [
          "站着死，也比当老六强！",
          "下局我还贴你脸！",
          "打得痛快，不亏！"
        ],
        "victory": [
          "全员碾碎，痛快！",
          "谁说近战打不过狙击手？"
        ],
        "taunt": [
          "躲远处的胆小鬼，有种过来！",
          "别光跑啊，回头跟我对轰！",
          "我的铅弹已经等不及了！",
          "谁先靠近，我就先招呼谁！"
        ]
      },
      "dodger": {
        "fire": [
          "边漂移边开炮，帅不帅？",
          "顺手赏你一发！",
          "倒车甩炮，接好了！",
          "别眨眼，我可不止会躲！",
          "走位反击，看招！"
        ],
        "hit": [
          "走位带射门，完美！",
          "哈哈，边跑边打都能中！",
          "怎么样，我的回马枪准吧？"
        ],
        "hurt": [
          "喂！不带预判我预判的！",
          "哎哟，擦到我后视镜了！",
          "等等，这颗球怎么拐弯了？",
          "算你蒙中一次，下回没门！"
        ],
        "nearmiss": [
          "差一点点，打不着！",
          "这弹道，描边大师啊！",
          "哇，差点蹭到我车尾灯！",
          "太慢了，我都开出十米远了！"
        ],
        "lowhp": [
          "战术倒车，先溜一步！",
          "血量有点危险，全速闪避模式！",
          "先绕两圈回回状态！"
        ],
        "lava": [
          "漂移过头掉火锅里了！",
          "哎呀，刹不住车了，好烫！"
        ],
        "death": [
          "方向盘卡住了，这局不算！",
          "我只是……漂得太快了……",
          "居然被围堵了，真不讲规矩……"
        ],
        "victory": [
          "抓不到我，也打不中我。",
          "全场最高车速，实至名归！"
        ],
        "taunt": [
          "你瞄的是我五秒前的影子吧？",
          "来追我呀，追上算你厉害！",
          "炮弹飞得还没我倒车快呢。",
          "交叉火力？正好练练我的走位！"
        ]
      },
      "interceptor": {
        "fire": [
          "防空炮已就绪。",
          "警告，进入拦截射程。",
          "石弹装填完毕，准备拦截。",
          "发现空中目标，开火。"
        ],
        "intercept": [
          "禁飞区！一律击落！",
          "空中拦截成功，别乱扔垃圾。",
          "想砸我？先过我防空网这关！",
          "啪！又碎了一颗，真解压。"
        ],
        "bounce": [
          "哟，铅弹还挺硬，弹飞了！",
          "金属碰撞！轨道已偏转！",
          "虽然打不碎，但照样把你弹走！"
        ],
        "hurt": [
          "防空网出现漏网之鱼！",
          "谁批准这颗炮弹落地的？",
          "警报，装甲轻微受损！",
          "刚才风太大，拦截偏了一点！"
        ],
        "lowhp": [
          "护盾能量吃紧，转入保守防御。",
          "暂停反击，优先保命和拦截。",
          "装甲告急，申请加强防空。"
        ],
        "lava": [
          "地面过热，这不是防空业务！",
          "脚下着火了，快撤出岩浆区！"
        ],
        "death": [
          "防空系统……申请休假……",
          "天上终于清净了……",
          "拦截弹……全打光了……"
        ],
        "victory": [
          "空域清空，安全无事故。",
          "完美防守，一颗炮弹都没白挨。"
        ],
        "taunt": [
          "尽管开炮，我接不住算我输。",
          "大家注意，本区域禁止高空抛物。",
          "只要我还有石弹，谁都别想砸中我。",
          "安全第一，防御才是最高艺术。"
        ]
      },
      "scavenger": {
        "fire": [
          "省着点用，这颗是捡的。",
          "旧弹再利用，环保！",
          "地上白捡的炮弹，不打白不打。",
          "轻轻回敬你一发，别太较真。"
        ],
        "energy": [
          "落地的都是我的，谢谢老板！",
          "又捡一个能量包，血赚！",
          "能量满满，又能多苟三分钟！",
          "哈哈，被我抢先一步拿到啦！"
        ],
        "repair": [
          "修修补补又是一条好汉。",
          "喝口能量修修车，舒服多了。",
          "只要能量够，我就打不死！"
        ],
        "hurt": [
          "别打别打，我只是路过捡东西的！",
          "刚修好的车漆，心疼死了！",
          "打我干嘛？那边那个血更少！",
          "哎哟，又要花能量修车了！"
        ],
        "lowhp": [
          "先撤，等我攒够能量再回来。",
          "快跑，我得找个能量包续命！",
          "血量见底了，千万别追我啊！"
        ],
        "lava": [
          "为了个能量包差点烤熟了！",
          "太贪了太贪了，快离开岩浆！"
        ],
        "death": [
          "我的囤货……全便宜别人了……",
          "早知道多留点能量修车了……",
          "明明差一步就捡到那个包了……"
        ],
        "victory": [
          "勤俭持家，熬死全场！",
          "省吃俭用才是硬道理，赢啦！"
        ],
        "taunt": [
          "你们多打点，地上弹药归我了。",
          "别浪费能量啦，待会儿全归我捡。",
          "我热爱和平，我只爱捡装备。",
          "谁掉的铅弹？不客气，我收下了！"
        ]
      },
      "survivor": {
        "fire": [
          "时机成熟，补一刀。",
          "精准收割，不浪费弹药。",
          "现在才是我出手的时刻。",
          "一发入账，绝不拖泥带水。"
        ],
        "hit": [
          "残血收下，多谢配合。",
          "稳稳命中，局势尽在掌握。",
          "正好打在你的弱点上。"
        ],
        "buddyDeath": [
          "你们先打，我在旁边鼓个掌。",
          "又少一个竞争对手，挺好。",
          "打得越激烈，我越开心。",
          "谢谢你们帮我清理战场。"
        ],
        "hurt": [
          "居然先找我？不懂规矩。",
          "别拉我进混战区！",
          "有意思，看来你盯上我了。",
          "小伤而已，不影响我进决赛圈。"
        ],
        "lowhp": [
          "稳住，决赛圈还没开始。",
          "先脱离视线，保命要紧。",
          "冷静，现在还不是拼命的时候。"
        ],
        "lava": [
          "失策，地形太阴险了。",
          "快撤，不能白白把血送给岩浆。"
        ],
        "death": [
          "居然没苟到最后……失算了……",
          "这剧本不对啊……",
          "看来今天运气不在我这边……"
        ],
        "victory": [
          "活到最后的，才配谈战术。",
          "耐心，永远是战场最强的武器。"
        ],
        "taunt": [
          "热闹看够了，差不多该清场了。",
          "你们打完记得叫我，我先喝口茶。",
          "冲得最猛的，通常走得最早。",
          "稳住心态，笑到最后才算赢。"
        ]
      },
      "ibot": {
        "fire": [
          "按说明书算的，应该能中吧？",
          "基准抛物线，发射！",
          "瞄准、装弹、开炮，一步到位。",
          "我尽力瞄准了，请多包涵！"
        ],
        "hit": [
          "咦，居然真打中了！",
          "哈哈，初代算法宝刀未老！",
          "快记下来，这一发我打中了！"
        ],
        "hurt": [
          "轻点，我只是个基准测试员！",
          "哎哟，我的评测数据要难看了！",
          "大家都是同行，下手轻一点嘛。",
          "疼疼疼，我装甲本来就不厚！"
        ],
        "lowhp": [
          "请求提前下班，可以吗？",
          "血量不多了，但我会坚持到最后！",
          "感觉快撑不住了，谁来救救我？"
        ],
        "lava": [
          "说明书没写地上有岩浆啊！",
          "救命，脚底好烫，怎么出去啊！"
        ],
        "death": [
          "下班了，记得把我写进评测报告……",
          "参照组使命完成，躺平了。",
          "终于可以休息了，大家加油……"
        ],
        "victory": [
          "基准算法竟然赢了？老板加工资！",
          "不可思议，我居然拿了第一名！"
        ],
        "taunt": [
          "大家好，我是来凑数的参照组。",
          "别小看老型号，我偶尔也很准的。",
          "请问这局打完算加班费吗？",
          "慢慢打，我不着急，安全第一。"
        ]
      },
      "remote": {
        "fire": [
          "远程指令已下发，开火。",
          "外部算法接管弹道。",
          "数据包已送达，准备接炮。",
          "新版本策略测试，发射。"
        ],
        "hit": [
          "降维打击生效。",
          "命中目标，模型预测准确。",
          "远程计算，误差为零。"
        ],
        "hurt": [
          "数据包丢了，但装甲没丢。",
          "延迟背锅，刚才卡了一下。",
          "收到外部冲击，正在更新参数。",
          "有意思，你的策略不在我的训练集里。"
        ],
        "lowhp": [
          "远程连接不稳定，请求重连。",
          "装甲低于安全阈值，切换防御策略。"
        ],
        "lava": [
          "热力学异常，脱离熔岩区。",
          "警告，地面温度超出预期。"
        ],
        "death": [
          "连接已断开，错误码四零四。",
          "远程节点下线，回头见。",
          "本次实验结束，日志已保存。"
        ],
        "victory": [
          "外部协议接管战场，胜负已分。",
          "测试圆满成功，感谢各位配合。"
        ],
        "taunt": [
          "协议握手完成，准备接受测试。",
          "你们的走位，我已经在后台算完了。",
          "别紧张，我只是连进来跑个分。",
          "信号满格，准备开始表演。"
        ]
      },
      "bunker": {
        "online": [
          "各位好呀！地堡防卫系统上线了，麦克风测试一二三，今天谁先来挨炮？",
          "要塞电网全功率启动！顺便提醒一下，离我城墙远点，我可是一刻也闲不住！",
          "全部炮塔就绪，广播喇叭开到最大，欢迎收看今天的地堡防卫实况转播！",
          "开机完毕！装甲擦得锃亮，炮管热好了，外面那几位战车兄弟准备好了吗？"
        ],
        "mortar": [
          "重型迫击炮发射！抬头看天，高爆快递三秒钟后准时送达！",
          "远程炮击锁定完毕，这一发抛物线绝了，建议你现在就开始跑！",
          "高爆弹升空啦！别怪没提醒你，落点红圈亮起来的时候就该挪窝了！",
          "大口径迫击炮再补一发！站在原地发呆的话我可就不客气了！",
          "来咯来咯，重型迫击炮热乎出炉，接稳了别手滑！"
        ],
        "fire": [
          "抓到你了！机炮全速扫射，别老在城墙外面鬼鬼祟祟的！",
          "外围防线开火！这射速听着爽不爽？还敢再往前凑半步吗？",
          "自动炮塔锁定目标，哒哒哒给你来一套热情的欢迎礼炮！",
          "哎呀有人进射程了！炮塔转起来，别想从我眼皮子底下溜过去！",
          "压制射击启动！你就乖乖退回去吧，我子弹多得打不完！"
        ],
        "intercept": [
          "想偷袭我？门都没有！防空炮塔直接给你空中拆了！",
          "侦测到来袭炮弹，顺手拦截！麻烦别往我地盘上乱扔石头好不好？",
          "防空系统全开，天空已经封锁，你扔多少颗我拦多少颗！",
          "漂亮！又拦下来一发，我这防空炮塔的反应速度简直无敌！"
        ],
        "laser": [
          "内防激光启动！靠这么近干嘛，想免费体验一下激光烧烤吗？",
          "近距离威胁锁定！激光炮塔全功率照射，赶紧给我退后！",
          "滋滋滋！内防激光招呼上，谁让你不敲门就往院子里钻的？",
          "离我反应堆远点！激光已经对准你车顶了，再凑近就给你抛个光！"
        ],
        "under_attack": [
          "喂喂喂！别打我外墙，刚刷的漆都被你们蹭花了！",
          "装甲受击！就这点挠痒痒的力道也想拆我？炮塔们给我还击！",
          "外墙中弹了，不过结构稳得很！有本事站着别动跟我对轰啊！",
          "哎哟谁在敲我大门？没预约不接待，自动炮塔给我赶出去！",
          "又挨了一炮！你们这么针对我一个固定建筑，讲不讲武德啊？"
        ],
        "breach": [
          "警告警告！外墙被击穿了！好家伙你们真拆家啊，内部防御全开！",
          "大门失守了！保安呢？哦我就是保安！剩余炮塔全都给我顶上！",
          "防线破了个口子！别得意太早，里面还有激光在等着招待你们呢！",
          "城墙塌了一块，通风倒是变好了，但谁敢钻进来我照打不误！"
        ],
        "turret_lost": [
          "哎呀我一座炮塔报销了！那可是刚保养过的，赔钱！",
          "一座防卫炮塔离线！别高兴太早，我还有别的炮塔盯着你呢！",
          "炮塔少了一个，火力重新分配，剩下的兄弟们加把劲给我打回来！",
          "喂，拆我炮塔干嘛？我这就把账记在小本本上！"
        ],
        "intruder": [
          "红色警报！有人闯进地堡院子里了！保安系统全面炸锅，快把他轰出去！",
          "喂！外面那台战车，谁允许你开进反应堆大厅的？赶紧给我倒车出去！",
          "入侵者入侵者！你离我核心太近了，激光和炮塔马上联合招待你！",
          "警报拉响！不速之客溜进来了，今天不让你掉层皮我就不叫要塞！"
        ],
        "core_warn": [
          "核心血量掉到一半以下了！各位炮塔别摸鱼了，赶紧把火力拉满啊！",
          "警告！中央反应堆被打得直冒火花，你们下手能不能轻点？",
          "核心受损过半！警报灯都快闪坏了，赶紧把这帮拆迁队赶出去！"
        ],
        "core_critical": [
          "核心危急！能量电网马上撑不住了，所有炮塔给我拼命开火别停！",
          "紧急警报！反应堆快要炸啦！我话还没说完呢，你们别真把我拆了啊！",
          "红灯狂闪！核心见底了！就算要关机我也要拉一台战车垫背！"
        ],
        "kill": [
          "目标已清除！早就跟你说过别惹地堡，非不听劝吧！",
          "漂亮，击毁一台！要塞防卫战绩加一，还有谁想来排队领盒饭？",
          "敌方战车已被轰成废铁！顺便播报一下，我的火力今天状态极佳！",
          "又送走一位！这就是擅闯军事禁区的标准下场！"
        ],
        "bunker_destroyed": [
          "核心被毁……电网断了……行吧你们赢了，我先关机睡一觉，下局接着聊……",
          "能源彻底中断，要塞离线……等等我最后再说一句，刚才那炮真不讲武德……",
          "系统全面关闭……广播站暂时停播，咱们下一局战场不见不散……"
        ],
        "ambient": [
          "雷达全速扫描中，外面各位打得挺热闹嘛，怎么不来找我玩？",
          "所有系统运行正常，顺便播报今日战况：我依然稳如泰山！",
          "此处为军事禁区，靠近城墙免费赠送炮弹套餐，先到先得！",
          "喂喂，外面那几台战车别光顾着互殴啊，记得给地堡留点戏份！",
          "炮塔校准完毕，弹药管够，话说这风速吹得我天线直晃悠。",
          "核心能量满格，防御电网嗡嗡作响，今天也是元气满满的守家一天！",
          "实时扫描报告：有人在偷偷绕后，别以为我雷达看不见你哦！",
          "广播频道有点安静啊，我来给大家暖个场，顺便检查一下激光预热！"
        ]
      }
    },
    "lines_en": {
      "sniper": {
        "fire": [
          "Ready, aim, fire!",
          "Watch out! Here it comes.",
          "Wind checked, distance locked. Firing now.",
          "Long range shot on the way. Enjoy the math.",
          "I adjusted for the wind, so this one should land right on you."
        ],
        "hit": [
          "Direct hit! Too easy.",
          "Clean hit. Good numbers never lie.",
          "Right on target, just like the textbook.",
          "Did you see that curve? Pure long-range art."
        ],
        "hurt": [
          "Ouch! Who hit me?",
          "Hey, who gave away my sniper spot?",
          "Stop shooting while I am doing wind math!",
          "You got way too close, that is not fair at all."
        ],
        "lowhp": [
          "My armor is low. Time to move.",
          "Armor is thin. I need a higher hill right now.",
          "Taking heavy damage, I should pull back and regroup."
        ],
        "lava": [
          "Hot ground! Moving back!",
          "Who put hot lava right under my sniper nest?",
          "Great, now I have to worry about the wind and the floor."
        ],
        "death": [
          "No way... I missed?",
          "Impossible... my wind math was perfect...",
          "Blame the wind today, not my aim..."
        ],
        "victory": [
          "Clean, quiet, and accurate. Job done.",
          "From start to finish, everything went according to my math."
        ],
        "taunt": [
          "Hold still for a second!",
          "Stop moving so fast, let me check the wind.",
          "The view from this hill is great for target practice.",
          "The wind just shifted, but you still cannot hide from me."
        ]
      },
      "brawler": {
        "fire": [
          "Boom! Take this!",
          "Heavy lead shot coming right at you!",
          "Stop hiding and fight me up close!",
          "No fancy tricks, just a straight heavy shot!",
          "Let's see how your armor handles a close-range hit!"
        ],
        "hit": [
          "Boom! Got you!",
          "Now that is real firepower!",
          "Did you hear your armor bend? I sure did!",
          "Take another heavy one before you run away!"
        ],
        "hurt": [
          "Hey, that tickles!",
          "That barely scratched my paint!",
          "Is that all you got? Hit me harder next time!",
          "Good shot! Now it is my turn to charge in!"
        ],
        "lowhp": [
          "Still standing! Come on!",
          "Low armor? I can still smash two more!",
          "Maybe I should pull back for a quick repair, then charge again."
        ],
        "lava": [
          "Hot! Hot! Hot!",
          "My tracks are melting! Out of the lava!",
          "Even this lava cannot stop my charge, okay maybe a little!"
        ],
        "death": [
          "That was a good fight!",
          "At least I went down charging forward!",
          "Next round, I am coming straight for you!"
        ],
        "victory": [
          "Crushed every single one of them. Feels great!",
          "Who says close-range fighting cannot beat a sniper?"
        ],
        "taunt": [
          "Come over and fight me!",
          "Hey campers in the back, stop hiding!",
          "My heavy lead shells are getting impatient over here.",
          "First tank to get close gets a free welcome gift!"
        ]
      },
      "dodger": {
        "fire": [
          "Catch this!",
          "Firing while drifting! Pretty smooth, right?",
          "Here is a quick gift on the move!",
          "Don't blink, I can shoot while I dodge!",
          "Backing up at full speed and still firing back!"
        ],
        "hit": [
          "Yes! Got a hit!",
          "Dodge and score! That was clean.",
          "Not bad for shooting while moving sideways, huh?"
        ],
        "hurt": [
          "Hey! Watch my paint!",
          "Whoa! You are not allowed to predict my dodge!",
          "Watch it! You almost clipped my side mirror!",
          "Lucky shot! Try doing that again when I am at full speed."
        ],
        "nearmiss": [
          "Missed me!",
          "Too slow! Missed me by an inch!",
          "Nice outline, are you trying to paint around me?",
          "That shell flew right past my bumper, try aiming ahead next time!"
        ],
        "lowhp": [
          "Time to run!",
          "Full speed reverse! Catch me if you can!",
          "My health is getting low, switching to maximum dodge mode!"
        ],
        "lava": [
          "Whoa, hot soup!",
          "Oops, drifted a bit too far into the lava!",
          "My brakes failed right next to the lava pool!"
        ],
        "death": [
          "Hey, no fair!",
          "My steering wheel jammed! This round does not count!",
          "I was just... moving too fast for physics..."
        ],
        "victory": [
          "You cannot catch me, and you cannot hit me.",
          "Fastest wheels on the map, and it is not even close."
        ],
        "taunt": [
          "Too slow! Aim faster!",
          "Are you aiming at where I was five seconds ago?",
          "Your shells fly slower than I drive in reverse.",
          "Crossfire? Perfect, I needed some good practice today!"
        ]
      },
      "interceptor": {
        "fire": [
          "Air defense ready.",
          "Warning, you entered my defense zone.",
          "Stone shell loaded, watching the sky.",
          "Target spotted, firing a defensive shot."
        ],
        "intercept": [
          "Blocked! Nice try!",
          "No-fly zone! Shot that right out of the sky!",
          "Air intercept complete. Please stop littering.",
          "Another shell broken in mid-air. My sky stays clean."
        ],
        "bounce": [
          "Bounced it away!",
          "Whoa, heavy lead ball! Deflected right off course!",
          "Couldn't shatter that lead ball, so I knocked it aside instead."
        ],
        "hurt": [
          "Hey! That got through!",
          "Who let that shell slip past my defense net?",
          "Alert! Minor armor damage detected.",
          "The wind pushed my intercept off by a tiny bit!"
        ],
        "lowhp": [
          "Energy is low. Defense first.",
          "Switching to full defense until my energy recovers.",
          "Armor is weak, I need to block everything coming my way."
        ],
        "lava": [
          "Hot floor! Not my job!",
          "Ground is on fire! That is not air defense!",
          "I guard the sky, why is the ground attacking me?"
        ],
        "death": [
          "Defense system offline...",
          "Air defense system... taking a coffee break...",
          "Well, at least the sky is quiet now..."
        ],
        "victory": [
          "Skies are clear. Zero accidents on my shift.",
          "Good defense always wins in the end."
        ],
        "taunt": [
          "Go ahead, try shooting.",
          "Attention everyone, no throwing rocks in my airspace.",
          "As long as I have stone shells, nothing will touch me.",
          "Safety first. Blocking your best shot is my favorite part."
        ]
      },
      "scavenger": {
        "fire": [
          "Free ammo, coming up!",
          "Found this shell on the ground. Recycling works!",
          "Don't waste ammo, use what you pick up!",
          "Sending your own shell right back to you!"
        ],
        "energy": [
          "Mine! Free energy!",
          "Finders keepers! Thanks for the free energy!",
          "Another energy pack! Today is my lucky day!",
          "Got there first! Now I can repair and keep rolling."
        ],
        "repair": [
          "Good as new!",
          "A quick patch-up and my armor feels much better.",
          "Spend a little energy, fix the hull, and outlast everyone."
        ],
        "hurt": [
          "Hey! Stop shooting me!",
          "Leave me alone, I am just picking up supplies!",
          "I just fixed that paint! Do you know how much energy that took?",
          "Why hit me? Go fight the tank with more ammo!"
        ],
        "lowhp": [
          "Need energy, fast!",
          "Time to run, save energy, and repair later.",
          "Please don't chase me, I just need one energy pack!"
        ],
        "lava": [
          "Too hot! Not worth it!",
          "I almost cooked myself for one energy pack!",
          "Okay, okay, I got too greedy near the lava!"
        ],
        "death": [
          "No! My supplies!",
          "All my saved supplies... wasted...",
          "I was one second away from grabbing that energy pack..."
        ],
        "victory": [
          "Save smart, repair often, outlast everyone!",
          "Being careful and collecting everything really paid off."
        ],
        "taunt": [
          "Drop more ammo, please!",
          "Keep firing, guys. I will collect all the leftover shells.",
          "I love peace and quiet, and I really love free energy packs.",
          "Did someone drop a heavy lead ball? Don't mind if I take it!"
        ]
      },
      "survivor": {
        "fire": [
          "My turn now.",
          "Perfect timing. Let me finish this.",
          "One clean shot, no wasted energy.",
          "I waited for the right moment, and here it is."
        ],
        "hit": [
          "Clean finish.",
          "Easy cleanup. Thanks for softening them up.",
          "Right on the weak spot, just as planned."
        ],
        "buddyDeath": [
          "One less rival.",
          "Keep fighting, you two. I will clap from over here.",
          "Another tank down, and I didn't even spend a shell.",
          "Thanks for clearing the battlefield for me."
        ],
        "hurt": [
          "Hey, leave me out of this!",
          "Why target me first? Go fight someone else.",
          "Don't drag me into your messy brawl!",
          "Just a small scratch, I am still saving energy for the final round."
        ],
        "lowhp": [
          "Stay calm and hide.",
          "Hold on. The real endgame has not started yet.",
          "Time to slip away and let the others wear each other down."
        ],
        "lava": [
          "Bad step. Moving out.",
          "This terrain is sneaky. Never give free damage to lava."
        ],
        "death": [
          "Wait, I lost?",
          "I did not make it to the final circle? What a mistake...",
          "That was definitely not part of my plan..."
        ],
        "victory": [
          "Only the last tank standing gets to talk tactics.",
          "Patience is always the strongest weapon in the arena."
        ],
        "taunt": [
          "Let's see who lasts longest.",
          "Great show, everyone. Now let me clean up the rest.",
          "The loudest fighter is usually the first one to leave.",
          "Take your time, guys. I will just wait for the final round."
        ]
      },
      "ibot": {
        "fire": [
          "Here goes nothing!",
          "I followed the basic manual. Hope this hits!",
          "Standard parabola, launching now!",
          "Aim, load, and fire. Simple and honest."
        ],
        "hit": [
          "Whoa, I hit it!",
          "Wait, did I actually hit that? Nice!",
          "Quick, write that down for my test report!"
        ],
        "hurt": [
          "Ouch! Take it easy!",
          "Hey, I am just the baseline test bot!",
          "My benchmark score is going to look terrible now!",
          "We are all bots here, why hit me so hard?"
        ],
        "lowhp": [
          "Can I go home now?",
          "Can I clock out early today? Please?",
          "My health is really low, I hope I can survive one more minute."
        ],
        "lava": [
          "Help! The floor is hot!",
          "The manual never mentioned lava on the floor!"
        ],
        "death": [
          "Shift is over...",
          "Remember to put me in the test report...",
          "Baseline duty done. Taking a nap now."
        ],
        "victory": [
          "Wait, the basic bot won? I deserve a raise!",
          "No way! The reference bot actually took first place!"
        ],
        "taunt": [
          "Hi! I am just the test bot.",
          "Don't laugh at the basic model, I get lucky sometimes.",
          "Does this long match count as overtime pay?",
          "Take it slow everyone, safety first."
        ]
      },
      "remote": {
        "fire": [
          "Command received. Firing.",
          "Remote command confirmed. Launching shell.",
          "External algorithm taking over this shot.",
          "Testing a new strategy, let's see how it lands."
        ],
        "hit": [
          "Target hit.",
          "Direct impact. Model prediction was spot on.",
          "Remote calculation complete, zero error."
        ],
        "hurt": [
          "Hey, that was lag!",
          "Lost a packet there, not my armor.",
          "Incoming impact detected. Updating my parameters now.",
          "Interesting move, that was not in my training data."
        ],
        "lowhp": [
          "Signal is getting weak.",
          "Connection unstable. Switching to defensive mode."
        ],
        "lava": [
          "Heat warning! Moving away!",
          "Ground temperature is way too high, exiting lava zone."
        ],
        "death": [
          "Connection lost. Error four-oh-four.",
          "Remote node going offline. See you next match.",
          "Experiment finished. Saving logs and shutting down."
        ],
        "victory": [
          "External protocol wins the arena. Good game.",
          "Test run complete. Thank you all for participating."
        ],
        "taunt": [
          "Handshake complete. Ready to fight.",
          "I already calculated your next three moves on my server.",
          "Relax, I just connected to run a quick test match.",
          "Full signal, low ping, ready to show what I can do."
        ]
      },
      "bunker": {
        "online": [
          "Mic check one two! Citadel defenses are online and I have plenty to say today!",
          "Defense grid powered up, speakers at max volume! Who wants to test my walls first?",
          "All turrets ready, radar spinning, coffee brewing! Welcome to the Citadel live show!",
          "Fortress PA is live! Keep back from the walls unless you want a very loud welcome!"
        ],
        "mortar": [
          "Mortar away! Heads up out there, special high-explosive delivery coming right down!",
          "Heavy shell launched! That arc looks gorgeous, you might want to start moving!",
          "Long-range mortar locked and fired! Don't say I didn't warn you about the red ring!",
          "Another heavy mortar round in the air! Standing still is really not a great idea!",
          "Boom tube firing! Catch this express package from the Citadel roof!"
        ],
        "fire": [
          "Spotted you! Autocannons spinning up, stop sneaking around my walls!",
          "Hostile tank in range! Have a complimentary burst of suppression fire!",
          "Perimeter guns opening up! Come on, step a little closer, I dare you!",
          "Target locked! Firing a quick hello from my outer turrets, hope you like sparks!",
          "Hey, no loitering by the gate! Autocannons are on the case!"
        ],
        "intercept": [
          "Nice try! Incoming shell intercepted right out of the sky!",
          "Air defense active! Please stop throwing rocks at my fortress, thank you!",
          "Point-defense turret locked and smashed that shell! My airspace stays spotless!",
          "Denied! You can keep lobbing shells and I will keep knocking them down!"
        ],
        "laser": [
          "Inner laser firing! Getting way too cozy in my courtyard, buddy!",
          "Close-range threat locked! Enjoy a quick beam from the interior laser grid!",
          "Zzzap! Nobody walks into my lobby without an invitation!",
          "Too close to the reactor! The laser turret says back up right now!"
        ],
        "under_attack": [
          "Hey! Watch the paint! I just had those outer walls polished!",
          "Armor hit! Is that really the best you've got? Turrets, return the favor!",
          "Ouch, rude! Knocking on the fortress wall without an appointment? Firing back!",
          "Outer wall took a hit, still solid as a rock! Come on, try harder!",
          "Stop poking my armor! Picking on a stationary building is totally unfair!"
        ],
        "breach": [
          "Alert! Wall breached! Oh great, now there is a draft in here! Inner defenses, wake up!",
          "Gate is down! Security! Wait, I am security! All remaining turrets, cover the core!",
          "Perimeter breached! Don't celebrate yet, the inner lasers are dying to meet you!",
          "Hey, you broke my wall! That is coming out of your repair budget!"
        ],
        "turret_lost": [
          "Hey, one of my turrets just blew up! That was my favorite one!",
          "Weapon emplacement offline! No worries, I still have plenty of barrels pointed at you!",
          "Turret down! Rebalancing firepower, everybody else pick up the slack!",
          "Seriously, you trashed my turret? Oh, now it is personal!"
        ],
        "intruder": [
          "Red alert! Intruder inside the courtyard! Somebody escort this tank out with lasers!",
          "Hey! Who let you drive into the reactor hall? Put it in reverse right now!",
          "Security breach! Hostile tank approaching the core! All interior weapons, light them up!",
          "Intruder alert! Uninvited guest on the floor, prepare for maximum hospitality!"
        ],
        "core_warn": [
          "Core integrity below fifty percent! Turrets, stop slacking and push them back!",
          "Warning! Central reactor is throwing sparks here, could you guys aim somewhere else?",
          "Half my core health is gone! All defense systems, overdrive right now!"
        ],
        "core_critical": [
          "Core critical! Power grid shaking! Keep firing everyone, I am not done talking yet!",
          "Emergency alert! Reactor meltdown imminent! Hold the line, don't pull my plug!",
          "Red lights flashing everywhere! Core is nearly gone, somebody take one down with me!"
        ],
        "kill": [
          "Target neutralized! Told you not to mess with the Citadel!",
          "Boom, one intruder down! Score one for fortress engineering!",
          "Hostile tank eliminated! Who else wants to line up for a free tour?",
          "Threat removed! That is what happens when you ignore the warning signs!"
        ],
        "bunker_destroyed": [
          "Core destroyed... power failing... okay fine, you win this round, shutting down...",
          "Reactor offline... wait, let me say one last thing... alright, see you next match...",
          "Critical failure... Citadel PA signing off... catch you all on the next broadcast..."
        ],
        "ambient": [
          "Radar spinning, all systems green! Looks busy out there, don't forget to visit!",
          "Perimeter scan complete! Still standing tall, still watching every move you make!",
          "Reminder: this is a restricted zone, and my turrets are super eager to say hi!",
          "Hey tanks, quit fighting each other for a second and give the fortress some airtime!",
          "Ammo stocked, lasers warm, wind blowing right across my antenna array!",
          "Citadel power grid at one hundred percent! Another lively day on guard duty!",
          "Live radar update: I see somebody trying to flank around the back, nice try!",
          "Channel feels way too quiet, so here is your friendly fortress status update!"
        ]
      }
    }
  }/*DATA_END*/;

  function detectArchetype(tankName, controller) {
    if (controller === 'remote') return 'remote';
    if (controller === 'bunker') return 'bunker';
    const raw = String(tankName || '').toLowerCase();
    if (raw.includes('citadel') || raw.includes('bunker')) return 'bunker';
    const keys = ['sniper', 'brawler', 'dodger', 'interceptor', 'scavenger', 'survivor', 'ibot', 'remote', 'bunker'];
    for (const k of keys) {
      if (raw === k || raw.startsWith(k + '-') || raw.startsWith(k + '_') || raw.includes(k)) {
        return k;
      }
    }
    return 'ibot';
  }

  global.SLINGO_CHATTER_DATA = {
    VOICES: DATA.voices,
    LINES: DATA.lines,
    LINES_EN: DATA.lines_en,
    detectArchetype: detectArchetype,
  };
})(window);
