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
        "pitch": 0.92,
        "speaker": "zh_male_m191_uranus_bigtts",
        "enSpeaker": "en_male_tim_uranus_bigtts",
        "speechRate": -12,
        "enSpeechRate": -14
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
          "地堡防御系统已上线。",
          "要塞防卫电网启动，请保持安全距离。",
          "全部炮塔就绪，进入警戒状态。"
        ],
        "mortar": [
          "重型迫击炮发射，注意头顶。",
          "远程炮击已锁定目标，正在开火。",
          "高爆弹升空，请撤离落点区域。"
        ],
        "fire": [
          "发现目标，机炮开火。",
          "外围防线启动压制射击。",
          "敌方战车进入射程，自动炮塔正在拦截。"
        ],
        "intercept": [
          "侦测到来袭炮弹，正在拦截。",
          "防空炮塔启动，天空已封锁。"
        ],
        "laser": [
          "内防激光启动！",
          "近距离威胁锁定，激光炮塔开火。"
        ],
        "under_attack": [
          "装甲受击。",
          "外墙遭到炮火攻击，结构依然稳固。",
          "防线受到火力袭击，正在反击。"
        ],
        "breach": [
          "警告，外墙已被击穿！",
          "大门失守，切换至内部防御模式。",
          "防线出现缺口，所有剩余炮塔集中护卫核心。"
        ],
        "turret_lost": [
          "一座炮塔已被摧毁。",
          "防卫武器离线，正在重新分配火力。"
        ],
        "intruder": [
          "红色警报，有敌军闯入地堡内部！",
          "警告，敌方战车正在逼近反应堆核心。"
        ],
        "core_warn": [
          "核心受损，完整度低于一半！",
          "警告，中央反应堆正在承受猛烈攻击。"
        ],
        "core_critical": [
          "核心危急！能量电网即将崩溃！",
          "紧急警报，反应堆即将失守！"
        ],
        "kill": [
          "目标已清除。",
          "敌方战车已被地堡火力击毁。"
        ],
        "bunker_destroyed": [
          "核心被毁，系统正在关闭。",
          "能源中断，要塞防卫全面离线。"
        ],
        "ambient": [
          "所有系统运行正常。",
          "正在扫描战场外围。",
          "此处为军事禁区，靠近城墙的战车将遭到攻击。"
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
          "Bunker defenses are online.",
          "Defense grid active. Stay clear.",
          "Citadel security is online. All turrets are ready.",
          "Warning. Fortress defense systems are active. Keep your distance."
        ],
        "mortar": [
          "Mortar firing! Watch the sky!",
          "Heavy shell away.",
          "Mortar locked on target. Firing heavy round now.",
          "Long-range bombardment launched. Clear the impact zone immediately."
        ],
        "fire": [
          "Target spotted. Opening fire.",
          "Autocannon active.",
          "Hostile tank in range. Firing suppression burst.",
          "Perimeter guns engaging target. Fall back from the gate."
        ],
        "intercept": [
          "Incoming shell! Intercepting!",
          "Air defense active.",
          "Enemy shell detected. Launching point-defense interceptor.",
          "Airspace is locked down. Incoming artillery will be shot down."
        ],
        "laser": [
          "Laser defense active!",
          "Inner defense firing!",
          "Close-range threat detected. Inner laser is engaging.",
          "You are too close to the reactor. Laser grid is live."
        ],
        "under_attack": [
          "Armor hit!",
          "We are under attack.",
          "Outer wall took a hit. Armor is still holding.",
          "Enemy fire detected on the perimeter. Returning fire now."
        ],
        "breach": [
          "Warning! Wall breached!",
          "Gate down! Stay alert!",
          "Alert! Outer defense breached. Switching to inner security.",
          "Perimeter armor has failed. All remaining turrets, protect the core."
        ],
        "turret_lost": [
          "Turret down!",
          "Weapon offline.",
          "Defense turret destroyed. Adjusting firing coverage.",
          "One weapon emplacement is offline. Other turrets are still active."
        ],
        "intruder": [
          "Intruder inside! Red alert!",
          "Enemy inside the bunker!",
          "Warning! Hostile vehicle has entered the inner courtyard.",
          "Security breach detected. An enemy tank is approaching the reactor core."
        ],
        "core_warn": [
          "Core damaged! Fifty percent left!",
          "Reactor under fire!",
          "Warning. Central reactor integrity has dropped below half.",
          "Alert. The main core is taking heavy damage. Defend the chamber."
        ],
        "core_critical": [
          "Core critical! Danger!",
          "Reactor failing!",
          "Critical alert! Reactor core is about to collapse.",
          "Emergency. Power grid unstable. Core meltdown is imminent."
        ],
        "kill": [
          "Target destroyed.",
          "Threat removed.",
          "Hostile tank neutralized by bunker defenses.",
          "One intruder down. Perimeter defense remains in control."
        ],
        "bunker_destroyed": [
          "Core destroyed. Shutting down.",
          "Power lost. Defenses offline.",
          "Reactor offline. All fortress weapons are powering down.",
          "Critical failure. The citadel has fallen. Emergency shutdown complete."
        ],
        "ambient": [
          "All systems normal.",
          "Scanning the battlefield.",
          "Perimeter scan complete. All defense turrets are standing by.",
          "This is a restricted zone. Any tank approaching the walls will be fired upon.",
          "Citadel power grid is stable. Radar is tracking all nearby vehicles."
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
