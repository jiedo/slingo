// Slingo Battlefield Radio: Tank Personas & Lean Pre-generated Voice Corpus.
// Pure data module (shared with cmd/gen-voices via DATA_START / DATA_END markers).
(function (global) {
  'use strict';

  const DATA = /*DATA_START*/{
    "voices": {
      "sniper": {
        "label": "隐蔽狙击手",
        "tag": "SNIPER",
        "color": "#38bdf8",
        "pitch": 0.96,
        "speaker": "zh_male_m191_uranus_bigtts",
        "speechRate": -5
      },
      "brawler": {
        "label": "重装突击手",
        "tag": "BRAWLER",
        "color": "#f97316",
        "pitch": 0.88,
        "speaker": "zh_male_xionger_uranus_bigtts",
        "speechRate": 5
      },
      "dodger": {
        "label": "闪避游侠",
        "tag": "DODGER",
        "color": "#a855f7",
        "pitch": 1.08,
        "speaker": "zh_male_huolixiaoge_uranus_bigtts",
        "speechRate": 15
      },
      "interceptor": {
        "label": "防空堡垒",
        "tag": "INTERCEPTOR",
        "color": "#22d3ee",
        "pitch": 1.0,
        "speaker": "zh_female_vv_uranus_bigtts",
        "speechRate": 0
      },
      "scavenger": {
        "label": "拾荒续航者",
        "tag": "SCAVENGER",
        "color": "#facc15",
        "pitch": 1.06,
        "speaker": "zh_male_naiqimengwa_uranus_bigtts",
        "speechRate": 10
      },
      "survivor": {
        "label": "终局生存者",
        "tag": "SURVIVOR",
        "color": "#4ade80",
        "pitch": 0.98,
        "speaker": "zh_female_wenroushunv_uranus_bigtts",
        "speechRate": -5
      },
      "ibot": {
        "label": "基准实习生",
        "tag": "IBOT",
        "color": "#94a3b8",
        "pitch": 0.94,
        "speaker": "zh_male_m191_uranus_bigtts",
        "speechRate": -10
      },
      "remote": {
        "label": "外来黑盒",
        "tag": "REMOTE",
        "color": "#f43f5e",
        "pitch": 1.04,
        "speaker": "zh_female_vv_uranus_bigtts",
        "speechRate": 5
      }
    },
    "lines": {
      "sniper": {
        "fire": [
          "风偏修正完毕，请查收。",
          "三百米抛物线，已寄出。"
        ],
        "hit": [
          "教科书级弹道，不谢。",
          "正中目标，数学从不骗人。"
        ],
        "hurt": [
          "谁暴露了我的狙击点？",
          "别打扰我算微积分！"
        ],
        "lowhp": [
          "装甲告急，申请换个高地。"
        ],
        "lava": [
          "谁把热源放狙击点底下的？"
        ],
        "death": [
          "我的弹道公式……不可能有错……",
          "今天这风，绝对不讲科学……"
        ],
        "victory": [
          "优雅的远程艺术，收工。"
        ],
        "taunt": [
          "站好别动，让我测个风速。"
        ]
      },
      "brawler": {
        "fire": [
          "吃我一记贴脸铅弹！",
          "别躲了，正面硬刚！"
        ],
        "hit": [
          "轰碎它！这才叫火力！",
          "听见铁皮凹进去的声音没？"
        ],
        "hurt": [
          "这点擦伤，连漆都没掉！",
          "就这力道？挠痒痒呢！"
        ],
        "lowhp": [
          "老子还能再撞三个！"
        ],
        "lava": [
          "烫烫烫！履带要烤化了！"
        ],
        "death": [
          "站着死，也比当老六强！",
          "下局我还贴你脸！"
        ],
        "victory": [
          "全员碾碎，痛快！"
        ],
        "taunt": [
          "躲远处的胆小鬼，有种过来！"
        ]
      },
      "dodger": {
        "fire": [
          "边漂移边开炮，帅不帅？",
          "顺手赏你一发！"
        ],
        "hit": [
          "走位带射门，完美！"
        ],
        "hurt": [
          "喂！不带预判我预判的！",
          "哎哟，擦到我后视镜了！"
        ],
        "nearmiss": [
          "差一点点，打不着！",
          "这弹道，描边大师啊！"
        ],
        "lowhp": [
          "战术倒车，先溜一步！"
        ],
        "lava": [
          "漂移过头掉火锅里了！"
        ],
        "death": [
          "方向盘卡住了，这局不算！",
          "我只是……漂得太快了……"
        ],
        "victory": [
          "抓不到我，也打不中我。"
        ],
        "taunt": [
          "你瞄的是我五秒前的影子吧？"
        ]
      },
      "interceptor": {
        "fire": [
          "防空炮已就绪。",
          "警告，进入拦截射程。"
        ],
        "intercept": [
          "禁飞区！一律击落！",
          "空中拦截成功，别乱扔垃圾。"
        ],
        "bounce": [
          "哟，铅弹还挺硬，弹飞了！"
        ],
        "hurt": [
          "防空网出现漏网之鱼！",
          "谁批准这颗炮弹落地的？"
        ],
        "lowhp": [
          "护盾能量吃紧，转入保守防御。"
        ],
        "lava": [
          "地面过热，这不是防空业务！"
        ],
        "death": [
          "防空系统……申请休假……",
          "天上终于清净了……"
        ],
        "victory": [
          "空域清空，安全无事故。"
        ],
        "taunt": [
          "尽管开炮，算我能接不住算我输。"
        ]
      },
      "scavenger": {
        "fire": [
          "省着点用，这颗是捡的。",
          "旧弹再利用，环保！"
        ],
        "energy": [
          "落地的都是我的，谢谢老板！",
          "又捡一个能量包，血赚！"
        ],
        "repair": [
          "修修补补又是一条好汉。"
        ],
        "hurt": [
          "别打别打，我只是路过捡东西的！",
          "刚修好的车漆，心疼死了！"
        ],
        "lowhp": [
          "先撤，等我攒够能量再回来。"
        ],
        "lava": [
          "为了个能量包差点烤熟了！"
        ],
        "death": [
          "我的囤货……全便宜别人了……",
          "早知道多留点能量修车了……"
        ],
        "victory": [
          "勤俭持家，熬死全场！"
        ],
        "taunt": [
          "你们多打点，地上弹药归我了。"
        ]
      },
      "survivor": {
        "fire": [
          "时机成熟，补一刀。",
          "精准收割，不浪费弹药。"
        ],
        "hit": [
          "残血收下，多谢配合。"
        ],
        "buddyDeath": [
          "你们先打，我在旁边鼓个掌。",
          "又少一个竞争对手，挺好。"
        ],
        "hurt": [
          "居然先找我？不懂规矩。",
          "别拉我进混战区！"
        ],
        "lowhp": [
          "稳住，决赛圈还没开始。"
        ],
        "lava": [
          "失策，地形太阴险了。"
        ],
        "death": [
          "居然没苟到最后……失算了……",
          "这剧本不对啊……"
        ],
        "victory": [
          "活到最后的，才配谈战术。"
        ],
        "taunt": [
          "热闹看够了，差不多该清场了。"
        ]
      },
      "ibot": {
        "fire": [
          "按说明书算的，应该能中吧？",
          "基准抛物线，发射！"
        ],
        "hit": [
          "咦，居然真打中了！"
        ],
        "hurt": [
          "轻点，我只是个基准测试员！",
          "哎哟，我的评测数据要难看了！"
        ],
        "lowhp": [
          "请求提前下班，可以吗？"
        ],
        "lava": [
          "说明书没写地上有岩浆啊！"
        ],
        "death": [
          "下班了，记得把我写进评测报告……",
          "参照组使命完成，躺平了。"
        ],
        "victory": [
          "基准算法竟然赢了？老板加工资！"
        ],
        "taunt": [
          "大家好，我是来凑数的参照组。"
        ]
      },
      "remote": {
        "fire": [
          "远程指令已下发，开火。",
          "外部算法接管弹道。"
        ],
        "hit": [
          "降维打击生效。"
        ],
        "hurt": [
          "数据包丢了，但装甲没丢。",
          "延迟背锅，刚才卡了一下。"
        ],
        "lowhp": [
          "远程连接不稳定，请求重连。"
        ],
        "lava": [
          "热力学异常，脱离熔岩区。"
        ],
        "death": [
          "连接已断开，错误码四零四。",
          "远程节点下线，回头见。"
        ],
        "victory": [
          "外部协议接管战场，胜负已分。"
        ],
        "taunt": [
          "协议握手完成，准备接受测试。"
        ]
      }
    }
  }/*DATA_END*/;

  function detectArchetype(tankName, controller) {
    if (controller === 'remote') return 'remote';
    const raw = String(tankName || '').toLowerCase();
    const keys = ['sniper', 'brawler', 'dodger', 'interceptor', 'scavenger', 'survivor', 'ibot', 'remote'];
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
    detectArchetype: detectArchetype,
  };
})(window);
