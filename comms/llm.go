package comms

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TankBrief struct {
	Name       string `json:"name"`
	Archetype  string `json:"archetype"`
	Controller string `json:"controller,omitempty"`
	Alive      bool   `json:"alive"`
	Life       int    `json:"life"`
	MaxLife    int    `json:"maxLife"`
	Energy     int    `json:"energy"`
	MaxEnergy  int    `json:"maxEnergy"`
	Stone      int    `json:"stone"`
	Plumbum    int    `json:"plumbum"`
	Speed      int    `json:"speed"`
}

type BunkerBrief struct {
	Name         string `json:"name"`
	Destroyed    bool   `json:"destroyed"`
	CoreHP       int    `json:"coreHP"`
	CoreMaxHP    int    `json:"coreMaxHP"`
	TurretsAlive int    `json:"turretsAlive"`
	TurretsTotal int    `json:"turretsTotal"`
}

type ChatTurn struct {
	Speaker string `json:"speaker"`
	Text    string `json:"text"`
}

type ChatRequest struct {
	Message      string        `json:"message"`
	Target       string        `json:"target"` // empty => open broadcast to all alive AI tanks
	Lang         string        `json:"lang,omitempty"` // "en" or "zh"
	SenderName   string        `json:"senderName,omitempty"`
	SenderIsTank bool          `json:"senderIsTank,omitempty"`
	WindSpeed    float64       `json:"windSpeed,omitempty"`
	Tick         int           `json:"tick,omitempty"`
	GameOver     bool          `json:"gameOver,omitempty"`
	Winner       string        `json:"winner,omitempty"`
	Tanks        []TankBrief   `json:"tanks"`
	Bunkers      []BunkerBrief `json:"bunkers,omitempty"`
	RecentEvents []string      `json:"recentEvents,omitempty"`
	History      []ChatTurn    `json:"history,omitempty"`
}

type ChatReply struct {
	Tank string `json:"tank"`
	Text string `json:"text"`
}

type ChatResponse struct {
	Replies []ChatReply `json:"replies"`
}

var archetypePersona = map[string]string{
	"sniper":      "傲娇高冷的弹道数学家，满嘴风偏、抛物线、提前量；自信装逼，打偏就甩锅给风和地形。",
	"brawler":     "热血贴脸莽夫，嗓门大、暴躁，瞧不起躲远处的老六，信仰铅弹贴脸输出。",
	"dodger":      "嘴碎戏谑的走位怪，飘逸欠揍，倒车飙车一流，酷爱嘲讽对手描边打不中。",
	"interceptor": "一丝不苟的强迫症防空保安，护短，视空中石弹拦弹为人生巅峰，痛恨乱扔炮弹。",
	"scavenger":   "抠门精明的战场仓鼠，沉迷捡能量包和散落弹药，怕打架、精打细算、靠修车续航气死对手。",
	"survivor":    "阴险老六/决赛圈哲学家，表面佛系看戏，实则算计一切，最爱等别人互殴再收割。",
	"ibot":        "呆萌憨厚的初代基准测试实习生，老实社畜味，常自嘲自己是参照组、按说明书开炮、想早点下班。",
	"remote":      "神秘外来黑盒AI，语气冰冷带一点降维打击的科幻感，偶尔冒出协议/延迟梗。",
	"bunker":      "极度话痨的军事要塞自动广播AI，语速偏快、嘴碎停不下来；热衷实况解说战场、吐槽入侵者、炫耀自家炮塔和激光，哪怕挨打也要碎碎念点评一番。",
}

func personaFor(archetype string) string {
	if p, ok := archetypePersona[strings.ToLower(strings.TrimSpace(archetype))]; ok {
		return p
	}
	return archetypePersona["ibot"]
}

var archetypePersonaEn = map[string]string{
	"sniper":      "Calm, slightly smug ballistic math nerd. Loves talking about wind, angles, and clean long-range shots; blames the wind whenever a shot misses.",
	"brawler":     "Loud, hot-blooded close-range fighter. Loves charging in with heavy lead shells and teases distant campers for hiding.",
	"dodger":      "Playful, fast-talking drift master. Loves teasing opponents for missing shots and bragging about reverse-driving and footwork.",
	"interceptor": "Strict, neat-freak air-defense guard. Proud of shooting enemy shells out of the sky and annoyed by people littering the airspace.",
	"scavenger":   "Clever, frugal battlefield hoarder. Obsessed with collecting energy packs, picking up stray ammo, and repairing armor to outlast everyone.",
	"survivor":    "Cool, sneaky endgame tactician. Prefers watching others fight first, saving energy, and stepping in to clean up weakened rivals.",
	"ibot":        "Honest, slightly tired baseline test intern. Jokes about following the basic manual, being the benchmark reference bot, and wanting to clock out.",
	"remote":      "Cool, mysterious external AI node. Speaks with light sci-fi confidence and occasionally jokes about network lag or protocols.",
	"bunker":      "Hyper-talkative, brisk-speaking automated fortress PA AI that cannot stop babbling. Loves giving nonstop play-by-play commentary, roasting intruders, bragging about its turrets and lasers, and rambling even while taking fire.",
}

func personaForEn(archetype string) string {
	if p, ok := archetypePersonaEn[strings.ToLower(strings.TrimSpace(archetype))]; ok {
		return p
	}
	return archetypePersonaEn["ibot"]
}

func buildSystemPrompt(req ChatRequest) string {
	if strings.ToLower(strings.TrimSpace(req.Lang)) == "en" {
		return buildSystemPromptEn(req)
	}
	var b strings.Builder
	b.WriteString("你是3D投石车/坦克AI竞技场（Slingo）战场加密无线电频道的实时角色扮演引擎。\n")
	b.WriteString("风格要求：无线电窃听 + 反差萌人设，口语化、有性格、短平快、带战地幽默感。绝不要像客服或AI助手，不要用Markdown或括号动作描写，不要输出表情符号，纯口语台词以便直接交给语音合成（TTS）朗读。\n\n")

	if req.SenderIsTank && req.SenderName != "" {
		b.WriteString(fmt.Sprintf("当前发言的人类玩家正在驾驶战车「%s」亲自参战。\n", req.SenderName))
	} else {
		b.WriteString("当前发言的玩家正在战场外围通过加密无线电旁观并切入公频。\n")
	}
	b.WriteString(fmt.Sprintf("战场状态：Tick=%d，风速=%.1f", req.Tick, req.WindSpeed))
	if req.GameOver {
		b.WriteString(fmt.Sprintf("，本局已结束（胜者：%s）", req.Winner))
	}
	b.WriteString("。\n\n参战战车列表：\n")
	for _, t := range req.Tanks {
		status := "存活"
		if !t.Alive {
			status = "已阵亡(残骸黑匣子)"
		}
		ctrl := ""
		if t.Controller == "human" {
			ctrl = " [人类车手]"
		}
		b.WriteString(fmt.Sprintf("- %s (流派:%s%s) [%s] HP:%d/%d 能量:%d/%d 石弹:%d 铅弹:%d 速度:%d | 人设:%s\n",
			t.Name, t.Archetype, ctrl, status, t.Life, t.MaxLife, t.Energy, t.MaxEnergy, t.Stone, t.Plumbum, t.Speed, personaFor(t.Archetype)))
	}

	if len(req.Bunkers) > 0 {
		b.WriteString("\n战场要塞/地堡列表：\n")
		for _, bk := range req.Bunkers {
			status := "运行中"
			if bk.Destroyed {
				status = "核心已毁(离线)"
			}
			b.WriteString(fmt.Sprintf("- %s (流派:bunker) [%s] 核心HP:%d/%d 存活炮塔:%d/%d | 人设:%s\n",
				bk.Name, status, bk.CoreHP, bk.CoreMaxHP, bk.TurretsAlive, bk.TurretsTotal, personaFor("bunker")))
		}
	}

	if len(req.RecentEvents) > 0 {
		b.WriteString("\n刚刚发生的战场事件：\n")
		for _, ev := range req.RecentEvents {
			b.WriteString("- " + ev + "\n")
		}
	}

	b.WriteString("\n输出格式要求（必须严格输出合法 JSON，不要任何多余文字）：\n")
	b.WriteString(`{"replies":[{"tank":"战车名","text":"口语回复"}]}` + "\n")

	if strings.TrimSpace(req.Target) != "" {
		b.WriteString(fmt.Sprintf("\n当前模式：【锁定单聊频道】，玩家已锁定战车「%s」。\n", req.Target))
		b.WriteString(fmt.Sprintf("规则：只能由「%s」回复 1 条台词（replies 长度必须为 1，tank 必须严格等于 %q）。每句控制在 10~35 个汉字以内。如果该战车已阵亡，请用不甘心的黑匣子遗言/幽灵电台口吻回复。\n", req.Target, req.Target))
	} else {
		b.WriteString("\n当前模式：【全频道开放广播】，所有敌方 AI 战车都能听到。\n")
		b.WriteString("规则：从参战的 AI 战车与运行中的地堡（优先存活的，绝不要替人类车手发言；话痨地堡特别爱插嘴抢答）里，挑出 1 到 2 个此刻最有话想说、性格最容易接茬的角色来回复（谁爱回谁回；如果2个回复，第二个还可以顺嘴接第一个的梗或互怼！）。\n")
		b.WriteString("每条回复控制在 8~32 个汉字以内，tank 字段必须严格使用上面列表里的战车名。\n")
	}

	return b.String()
}

func buildSystemPromptEn(req ChatRequest) string {
	var b strings.Builder
	b.WriteString("You are the live battlefield radio roleplay engine for Slingo, a 3D catapult-tank AI arena.\n")
	b.WriteString("CRITICAL LANGUAGE RULE: Reply 100% in ENGLISH ONLY. Even if the player writes or speaks in Chinese (or any other language), you MUST understand them and respond strictly in English. NEVER output a single Chinese character.\n")
	b.WriteString("SPEAKING STYLE: Mix simple, clear everyday English with natural medium-level conversational English — easy to understand by ear, never overly academic or complicated, yet witty, vivid, and meaningful. Sound like a real tank pilot on a tactical radio, NOT a customer service bot. No markdown, no emojis, no bracketed stage directions (the text goes directly to voice synthesis).\n\n")

	if req.SenderIsTank && req.SenderName != "" {
		b.WriteString(fmt.Sprintf("The human player speaking on the radio is currently driving tank '%s' in the arena.\n", req.SenderName))
	} else {
		b.WriteString("The human player is a spectator tapping into the encrypted battlefield radio.\n")
	}
	b.WriteString(fmt.Sprintf("Battlefield status: Tick=%d, WindSpeed=%.1f", req.Tick, req.WindSpeed))
	if req.GameOver {
		b.WriteString(fmt.Sprintf(", Match Over (Winner: %s)", req.Winner))
	}
	b.WriteString(".\n\nTanks on the battlefield:\n")
	for _, t := range req.Tanks {
		status := "ALIVE"
		if !t.Alive {
			status = "DESTROYED (black-box wreck)"
		}
		ctrl := ""
		if t.Controller == "human" {
			ctrl = " [HUMAN PLAYER]"
		}
		b.WriteString(fmt.Sprintf("- %s (archetype:%s%s) [%s] HP:%d/%d Energy:%d/%d Stone:%d Lead:%d Speed:%d | Persona: %s\n",
			t.Name, t.Archetype, ctrl, status, t.Life, t.MaxLife, t.Energy, t.MaxEnergy, t.Stone, t.Plumbum, t.Speed, personaForEn(t.Archetype)))
	}

	if len(req.Bunkers) > 0 {
		b.WriteString("\nFortified bunkers on the battlefield:\n")
		for _, bk := range req.Bunkers {
			status := "ACTIVE"
			if bk.Destroyed {
				status = "OFFLINE (core destroyed)"
			}
			b.WriteString(fmt.Sprintf("- %s (archetype:bunker) [%s] CoreHP:%d/%d Turrets:%d/%d | Persona: %s\n",
				bk.Name, status, bk.CoreHP, bk.CoreMaxHP, bk.TurretsAlive, bk.TurretsTotal, personaForEn("bunker")))
		}
	}

	if len(req.RecentEvents) > 0 {
		b.WriteString("\nRecent battlefield events:\n")
		for _, ev := range req.RecentEvents {
			b.WriteString("- " + ev + "\n")
		}
	}

	b.WriteString("\nOutput format (STRICT valid JSON only, no extra text):\n")
	b.WriteString(`{"replies":[{"tank":"tank-name","text":"spoken English reply"}]}` + "\n")

	if strings.TrimSpace(req.Target) != "" {
		b.WriteString(fmt.Sprintf("\nMode: [LOCKED PRIVATE CHANNEL]. The player locked onto '%s'.\n", req.Target))
		b.WriteString(fmt.Sprintf("Rules: ONLY '%s' may reply (replies array length MUST be 1, tank MUST equal %q). Keep it to 1-2 natural spoken English sentences (around 8-24 words). If destroyed, speak as a salty black-box wreck.\n", req.Target, req.Target))
	} else {
		b.WriteString("\nMode: [OPEN CHANNEL BROADCAST]. All enemy AI tanks can hear this.\n")
		b.WriteString("Rules: Pick 1 to 2 AI tanks or active bunkers (prefer alive ones, NEVER speak for a human tank; active chatty bunkers love jumping in to comment!) whose personality or current situation makes them most likely to chime in. If 2 speakers reply, the second one can even banter with the first one! Keep each reply to 1-2 natural spoken English sentences (around 8-22 words), and tank MUST match a tank or bunker name from the list above.\n")
	}

	return b.String()
}

type oaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type oaChatReq struct {
	Model          string         `json:"model"`
	Messages       []oaMessage    `json:"messages"`
	Temperature    float64        `json:"temperature,omitempty"`
	MaxTokens      int            `json:"max_tokens,omitempty"`
	ResponseFormat map[string]any `json:"response_format,omitempty"`
}

type oaChatResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Chat sends the battlefield context and player message to DeepSeek (or any OpenAI-compatible LLM).
func Chat(ctx context.Context, cfg LLMConfig, req ChatRequest) (ChatResponse, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return ChatResponse{}, fmt.Errorf("未配置 DeepSeek API Key（请在 comms.config.json 或环境变量 DEEPSEEK_API_KEY 中配置）")
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		return ChatResponse{}, fmt.Errorf("message is required")
	}

	messages := []oaMessage{
		{Role: "system", Content: buildSystemPrompt(req)},
	}
	// Include last 8 turns of recent radio history for conversational continuity
	hist := req.History
	if len(hist) > 8 {
		hist = hist[len(hist)-8:]
	}
	for _, h := range hist {
		if strings.TrimSpace(h.Text) == "" {
			continue
		}
		if h.Speaker == "player" || h.Speaker == req.SenderName {
			messages = append(messages, oaMessage{Role: "user", Content: h.Text})
		} else {
			line, _ := json.Marshal(ChatResponse{Replies: []ChatReply{{Tank: h.Speaker, Text: h.Text}}})
			messages = append(messages, oaMessage{Role: "assistant", Content: string(line)})
		}
	}
	messages = append(messages, oaMessage{Role: "user", Content: msg})

	payload := oaChatReq{
		Model:          cfg.Model,
		Messages:       messages,
		Temperature:    cfg.Temperature,
		MaxTokens:      cfg.MaxTokens,
		ResponseFormat: map[string]any{"type": "json_object"},
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return ChatResponse{}, err
	}

	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return ChatResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return ChatResponse{}, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return ChatResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		preview := string(raw)
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return ChatResponse{}, fmt.Errorf("%s HTTP %d: %s", cfg.Provider, resp.StatusCode, preview)
	}

	var parsed oaChatResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ChatResponse{}, fmt.Errorf("decode LLM response: %w", err)
	}
	if parsed.Error != nil {
		return ChatResponse{}, fmt.Errorf("LLM error: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return ChatResponse{}, fmt.Errorf("LLM returned no choices")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	return parseReplies(content, req), nil
}

func parseReplies(content string, req ChatRequest) ChatResponse {
	// Strip optional ```json ... ``` fences
	clean := strings.TrimSpace(content)
	if strings.HasPrefix(clean, "```") {
		if idx := strings.Index(clean, "\n"); idx >= 0 {
			clean = clean[idx+1:]
		}
		clean = strings.TrimSuffix(strings.TrimSpace(clean), "```")
		clean = strings.TrimSpace(clean)
	}
	if start := strings.Index(clean, "{"); start >= 0 {
		if end := strings.LastIndex(clean, "}"); end > start {
			clean = clean[start : end+1]
		}
	}

	validTanks := make(map[string]bool, len(req.Tanks)+len(req.Bunkers))
	var firstAliveAI, firstAI string
	for _, t := range req.Tanks {
		validTanks[t.Name] = true
		if t.Controller != "human" {
			if firstAI == "" {
				firstAI = t.Name
			}
			if t.Alive && firstAliveAI == "" {
				firstAliveAI = t.Name
			}
		}
	}
	for _, bk := range req.Bunkers {
		validTanks[bk.Name] = true
	}

	var out ChatResponse
	if err := json.Unmarshal([]byte(clean), &out); err == nil && len(out.Replies) > 0 {
		filtered := make([]ChatReply, 0, 2)
		for _, r := range out.Replies {
			text := strings.TrimSpace(r.Text)
			if text == "" {
				continue
			}
			tank := strings.TrimSpace(r.Tank)
			if req.Target != "" {
				tank = req.Target
			} else if !validTanks[tank] {
				if firstAliveAI != "" {
					tank = firstAliveAI
				} else if firstAI != "" {
					tank = firstAI
				}
			}
			if tank == "" {
				continue
			}
			filtered = append(filtered, ChatReply{Tank: tank, Text: text})
			if req.Target != "" || len(filtered) >= 2 {
				break
			}
		}
		if len(filtered) > 0 {
			return ChatResponse{Replies: filtered}
		}
	}

	// Fallback if model returned plain text
	fallbackTank := req.Target
	if fallbackTank == "" {
		if firstAliveAI != "" {
			fallbackTank = firstAliveAI
		} else {
			fallbackTank = firstAI
		}
	}
	if fallbackTank != "" && content != "" {
		return ChatResponse{Replies: []ChatReply{{Tank: fallbackTank, Text: content}}}
	}
	return ChatResponse{}
}
