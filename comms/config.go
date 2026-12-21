package comms

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const (
	DefaultLLMBaseURL     = "https://api.deepseek.com/v1"
	DefaultLLMModel       = "deepseek-chat"
	DefaultTTSAPIURL      = "https://openspeech.bytedance.com/api/v3/tts/unidirectional"
	DefaultTTSResourceID  = "seed-tts-2.0"
	DefaultTTSSpeaker     = "zh_male_xionger_uranus_bigtts"
	DefaultConfigFilename = "comms.config.json"
)

type LLMConfig struct {
	Provider    string  `json:"provider"`
	BaseURL     string  `json:"baseUrl"`
	Model       string  `json:"model"`
	APIKey      string  `json:"apiKey"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"maxTokens"`
}

type VoiceOverride struct {
	Speaker    string `json:"speaker"`
	Model      string `json:"model"`
	SpeechRate *int   `json:"speechRate,omitempty"`
	Context    string `json:"context"`
}

type TTSConfig struct {
	APIURL     string `json:"apiUrl"`
	APIKey     string `json:"apiKey"`
	ResourceID string `json:"resourceId"`
	Model      string `json:"model"`
	Speaker    string `json:"speaker"`
	SpeechRate int    `json:"speechRate"`
	Context    string `json:"context"`
}

type Config struct {
	LLM      LLMConfig                `json:"llm"`
	TTS      TTSConfig                `json:"tts"`
	Voices   map[string]VoiceOverride `json:"voices"`
	VoicesEn map[string]VoiceOverride `json:"voicesEn"`
}

// DefaultVoices maps each tank archetype to a distinct Doubao TTS 2.0 speaker for Chinese (unhurried, clear pacing).
var DefaultVoices = map[string]VoiceOverride{
	"sniper":      {Speaker: "zh_male_ruyayichen_uranus_bigtts", SpeechRate: intPtr(-12)},
	"brawler":     {Speaker: "zh_male_dayi_uranus_bigtts", SpeechRate: intPtr(-2)},
	"dodger":      {Speaker: "zh_male_huolixiaoge_uranus_bigtts", SpeechRate: intPtr(0)},
	"interceptor": {Speaker: "zh_female_shuangkuaisisi_uranus_bigtts", SpeechRate: intPtr(-5)},
	"scavenger":   {Speaker: "zh_male_taocheng_uranus_bigtts", SpeechRate: intPtr(-2)},
	"survivor":    {Speaker: "zh_female_cancan_uranus_bigtts", SpeechRate: intPtr(-12)},
	"ibot":        {Speaker: "zh_male_m191_uranus_bigtts", SpeechRate: intPtr(-15)},
	"remote":      {Speaker: "zh_female_vv_uranus_bigtts", SpeechRate: intPtr(-5)},
	"bunker":      {Speaker: "zh_male_m191_uranus_bigtts", SpeechRate: intPtr(12), Context: "用语速偏快、精力充沛、碎碎念爱接话的话痨军事要塞广播语气清晰播报"},
}

// DefaultVoicesEn maps each tank archetype to a verified Doubao TTS 2.0 English/bilingual speaker (clear, comfortable pace).
var DefaultVoicesEn = map[string]VoiceOverride{
	"sniper":      {Speaker: "en_male_tim_uranus_bigtts", SpeechRate: intPtr(-15)},
	"brawler":     {Speaker: "zh_male_dayi_uranus_bigtts", SpeechRate: intPtr(-8)},
	"dodger":      {Speaker: "zh_male_shaonianzixin_uranus_bigtts", SpeechRate: intPtr(-6)},
	"interceptor": {Speaker: "en_female_dacey_uranus_bigtts", SpeechRate: intPtr(-12)},
	"scavenger":   {Speaker: "en_female_stokie_uranus_bigtts", SpeechRate: intPtr(-10)},
	"survivor":    {Speaker: "zh_female_cancan_uranus_bigtts", SpeechRate: intPtr(-16)},
	"ibot":        {Speaker: "zh_male_m191_uranus_bigtts", SpeechRate: intPtr(-18)},
	"remote":      {Speaker: "zh_female_vv_uranus_bigtts", SpeechRate: intPtr(-12)},
	"bunker":      {Speaker: "en_male_tim_uranus_bigtts", SpeechRate: intPtr(10), Context: "Speak at a brisk, lively, talkative pace like an overly chatty fortress PA announcer"},
}

func intPtr(v int) *int { return &v }

// LoadConfig reads comms.config.json (if present) and applies environment overrides.
func LoadConfig(root string) Config {
	cfg := Config{
		LLM: LLMConfig{
			Provider:    "deepseek",
			BaseURL:     DefaultLLMBaseURL,
			Model:       DefaultLLMModel,
			Temperature: 0.85,
			MaxTokens:   320,
		},
		TTS: TTSConfig{
			APIURL:     DefaultTTSAPIURL,
			ResourceID: DefaultTTSResourceID,
			Speaker:    DefaultTTSSpeaker,
			SpeechRate: 0,
		},
		Voices:   make(map[string]VoiceOverride),
		VoicesEn: make(map[string]VoiceOverride),
	}

	path := filepath.Join(root, DefaultConfigFilename)
	if raw, err := os.ReadFile(path); err == nil {
		var fileCfg Config
		if err := json.Unmarshal(raw, &fileCfg); err == nil {
			if s := strings.TrimSpace(fileCfg.LLM.Provider); s != "" {
				cfg.LLM.Provider = s
			}
			if s := strings.TrimSpace(fileCfg.LLM.BaseURL); s != "" {
				cfg.LLM.BaseURL = strings.TrimRight(s, "/")
			}
			if s := strings.TrimSpace(fileCfg.LLM.Model); s != "" {
				cfg.LLM.Model = s
			}
			if s := strings.TrimSpace(fileCfg.LLM.APIKey); s != "" {
				cfg.LLM.APIKey = s
			}
			if fileCfg.LLM.Temperature > 0 {
				cfg.LLM.Temperature = fileCfg.LLM.Temperature
			}
			if fileCfg.LLM.MaxTokens > 0 {
				cfg.LLM.MaxTokens = fileCfg.LLM.MaxTokens
			}

			if s := strings.TrimSpace(fileCfg.TTS.APIURL); s != "" {
				cfg.TTS.APIURL = s
			}
			if s := strings.TrimSpace(fileCfg.TTS.APIKey); s != "" {
				cfg.TTS.APIKey = s
			}
			if s := strings.TrimSpace(fileCfg.TTS.ResourceID); s != "" {
				cfg.TTS.ResourceID = s
			}
			if s := strings.TrimSpace(fileCfg.TTS.Model); s != "" {
				cfg.TTS.Model = s
			}
			if s := strings.TrimSpace(fileCfg.TTS.Speaker); s != "" {
				cfg.TTS.Speaker = s
			}
			if fileCfg.TTS.SpeechRate != 0 {
				cfg.TTS.SpeechRate = fileCfg.TTS.SpeechRate
			}
			if s := strings.TrimSpace(fileCfg.TTS.Context); s != "" {
				cfg.TTS.Context = s
			}
			for k, v := range fileCfg.Voices {
				cfg.Voices[strings.ToLower(strings.TrimSpace(k))] = v
			}
			for k, v := range fileCfg.VoicesEn {
				cfg.VoicesEn[strings.ToLower(strings.TrimSpace(k))] = v
			}
		}
	}

	// Environment variable overrides
	if v := strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")); v != "" {
		cfg.LLM.APIKey = v
	}
	if v := strings.TrimSpace(os.Getenv("DEEPSEEK_BASE_URL")); v != "" {
		cfg.LLM.BaseURL = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(os.Getenv("DEEPSEEK_MODEL")); v != "" {
		cfg.LLM.Model = v
	}
	if v := strings.TrimSpace(os.Getenv("DOUBAO_TTS_API_KEY")); v != "" {
		cfg.TTS.APIKey = v
	}
	if v := strings.TrimSpace(os.Getenv("DOUBAO_TTS_URL")); v != "" {
		cfg.TTS.APIURL = v
	}
	if v := strings.TrimSpace(os.Getenv("DOUBAO_TTS_RESOURCE_ID")); v != "" {
		cfg.TTS.ResourceID = v
	}

	return cfg
}

// ResolveVoice resolves the effective Doubao voice settings for Chinese (default).
func (c Config) ResolveVoice(archetype, reqSpeaker string, reqRate *int) VoiceSpec {
	return c.ResolveVoiceForLang("zh", archetype, reqSpeaker, reqRate)
}

// ResolveVoiceForLang resolves the effective Doubao voice settings for a given language ("en" or "zh").
func (c Config) ResolveVoiceForLang(lang, archetype, reqSpeaker string, reqRate *int) VoiceSpec {
	key := strings.ToLower(strings.TrimSpace(archetype))
	isEn := strings.ToLower(strings.TrimSpace(lang)) == "en"

	var ovr, def VoiceOverride
	if isEn {
		ovr = c.VoicesEn[key]
		def = DefaultVoicesEn[key]
	} else {
		ovr = c.Voices[key]
		def = DefaultVoices[key]
	}

	speaker := firstNonEmpty(ovr.Speaker, reqSpeaker, def.Speaker, c.TTS.Speaker, DefaultTTSSpeaker)
	model := firstNonEmpty(ovr.Model, def.Model, c.TTS.Model)
	context := firstNonEmpty(ovr.Context, def.Context)
	if !isEn {
		context = firstNonEmpty(context, c.TTS.Context)
	}

	rate := c.TTS.SpeechRate
	if def.SpeechRate != nil {
		rate = *def.SpeechRate
	}
	if reqRate != nil {
		rate = *reqRate
	}
	if ovr.SpeechRate != nil {
		rate = *ovr.SpeechRate
	}
	if rate < -50 {
		rate = -50
	} else if rate > 100 {
		rate = 100
	}

	return VoiceSpec{
		Speaker:    speaker,
		Model:      model,
		SpeechRate: rate,
		Context:    context,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
