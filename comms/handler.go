package comms

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var validSpeakerRe = regexp.MustCompile(`^[\w.-]{1,80}$`)

// Handler is an optional, self-contained HTTP plugin for battlefield radio chat (DeepSeek) and voice (Doubao TTS).
// It never touches core simulation, physics, engine, or AI bots.
type Handler struct {
	root      string
	cacheDir  string
	voicesDir string
}

func NewHandler(root string) *Handler {
	if root == "" {
		root = "."
	}
	return &Handler{
		root:      root,
		cacheDir:  filepath.Join(root, "data", "tts-cache"),
		voicesDir: filepath.Join(root, "data", "voices"),
	}
}

func (h *Handler) RegisterRoutes(register func(string, http.HandlerFunc)) {
	register("/api/comms/status", h.handleStatus)
	register("/api/comms/chat", h.handleChat)
	register("/api/comms/tts", h.handleTTS)
	register("/voices/", h.handleVoices)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET only"})
		return
	}
	cfg := LoadConfig(h.root)
	hasManifest := false
	if st, err := os.Stat(filepath.Join(h.voicesDir, "manifest.json")); err == nil && !st.IsDir() {
		hasManifest = true
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"llm": map[string]any{
			"ready":    cfg.LLM.APIKey != "" && cfg.LLM.BaseURL != "" && cfg.LLM.Model != "",
			"provider": cfg.LLM.Provider,
			"model":    cfg.LLM.Model,
		},
		"tts": map[string]any{
			"ready":       cfg.TTS.APIKey != "",
			"speaker":     cfg.TTS.Speaker,
			"pregenReady": hasManifest,
		},
	})
}

func (h *Handler) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST only"})
		return
	}
	cfg := LoadConfig(h.root)
	if cfg.LLM.APIKey == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "未配置 DeepSeek API Key（请复制 comms.config.example.json 为 comms.config.json 或设置 DEEPSEEK_API_KEY）",
		})
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return
	}

	resp, err := Chat(r.Context(), cfg.LLM, req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type ttsRequest struct {
	Text       string `json:"text"`
	Archetype  string `json:"archetype"`
	Lang       string `json:"lang,omitempty"`
	Speaker    string `json:"speaker,omitempty"`
	SpeechRate *int   `json:"speechRate,omitempty"`
}

func (h *Handler) handleTTS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST only"})
		return
	}
	cfg := LoadConfig(h.root)
	if cfg.TTS.APIKey == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "未配置豆包 TTS API Key（请配置 comms.config.json 或 DOUBAO_TTS_API_KEY）",
		})
		return
	}

	var req ttsRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text required"})
		return
	}
	runes := []rune(text)
	if len(runes) > 200 {
		text = string(runes[:200])
	}

	reqSpeaker := ""
	if validSpeakerRe.MatchString(req.Speaker) {
		reqSpeaker = req.Speaker
	}
	spec := cfg.ResolveVoiceForLang(req.Lang, req.Archetype, reqSpeaker, req.SpeechRate)
	mp3, hit, err := SynthesizeCached(r.Context(), h.cacheDir, cfg.TTS, spec, text)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	if hit {
		w.Header().Set("X-TTS-Cache", "hit")
	} else {
		w.Header().Set("X-TTS-Cache", "miss")
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(mp3)
}

func (h *Handler) handleVoices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, "/voices/")
	if rel == "" || strings.Contains(rel, "..") || strings.ContainsAny(rel, `/\`) {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(h.voicesDir, rel)
	if st, err := os.Stat(full); err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, full)
}
