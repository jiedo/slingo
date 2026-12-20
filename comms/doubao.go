package comms

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const SampleRate = 24000

type VoiceSpec struct {
	Speaker    string
	Model      string
	SpeechRate int
	Context    string
}

// SplitJSONObjects splits concatenated JSON objects returned by Doubao streaming HTTP TTS.
func SplitJSONObjects(body []byte) ([]map[string]any, error) {
	var out []map[string]any
	depth := 0
	start := -1
	inStr := false
	esc := false
	for i, b := range body {
		if inStr {
			if esc {
				esc = false
			} else if b == '\\' {
				esc = true
			} else if b == '"' {
				inStr = false
			}
			continue
		}
		switch b {
		case '"':
			inStr = true
		case '{':
			if depth == 0 {
				start = i
			}
			depth++
		case '}':
			if depth > 0 {
				depth--
				if depth == 0 && start >= 0 {
					var obj map[string]any
					if err := json.Unmarshal(body[start:i+1], &obj); err != nil {
						return nil, fmt.Errorf("invalid TTS JSON chunk: %w", err)
					}
					out = append(out, obj)
					start = -1
				}
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("incomplete TTS JSON response")
	}
	return out, nil
}

func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CacheKey computes a deterministic SHA-1 cache key for a TTS request.
func CacheKey(cfg TTSConfig, spec VoiceSpec, text string) string {
	payload, _ := json.Marshal([]any{cfg.ResourceID, spec.Model, spec.Speaker, spec.SpeechRate, spec.Context, text})
	sum := sha1.Sum(payload)
	return hex.EncodeToString(sum[:])
}

// Synthesize calls Doubao (Volcengine) seed-tts v3 unidirectional HTTP API and returns MP3 bytes.
func Synthesize(ctx context.Context, cfg TTSConfig, spec VoiceSpec, text string) ([]byte, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("missing Doubao TTS apiKey (configure comms.config.json or DOUBAO_TTS_API_KEY)")
	}
	reqParams := map[string]any{
		"text":    text,
		"speaker": spec.Speaker,
		"audio_params": map[string]any{
			"format":      "mp3",
			"sample_rate": SampleRate,
			"speech_rate": spec.SpeechRate,
		},
	}
	if spec.Model != "" {
		reqParams["model"] = spec.Model
	}
	if spec.Context != "" {
		addBytes, _ := json.Marshal(map[string]any{"context_texts": []string{spec.Context}})
		reqParams["additions"] = string(addBytes)
	}

	reqBody, err := json.Marshal(map[string]any{"req_params": reqParams})
	if err != nil {
		return nil, err
	}

	apiURL := cfg.APIURL
	if apiURL == "" {
		apiURL = DefaultTTSAPIURL
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Key", cfg.APIKey)
	httpReq.Header.Set("X-Api-Resource-Id", cfg.ResourceID)
	httpReq.Header.Set("X-Api-Request-Id", newRequestID())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		preview := string(body)
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return nil, fmt.Errorf("Doubao TTS HTTP %d logid=%s: %s", resp.StatusCode, resp.Header.Get("x-tt-logid"), preview)
	}

	objs, err := SplitJSONObjects(body)
	if err != nil {
		return nil, err
	}

	var mp3 bytes.Buffer
	for _, obj := range objs {
		var b64 string
		if s, ok := obj["data"].(string); ok && s != "" {
			b64 = s
		} else if s, ok := obj["audio"].(string); ok && s != "" {
			b64 = s
		}
		if b64 != "" {
			chunk, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				return nil, fmt.Errorf("decode TTS base64 chunk: %w", err)
			}
			mp3.Write(chunk)
			continue
		}
		if codeVal, ok := obj["code"].(float64); ok {
			code := int(codeVal)
			if code != 0 && code != 20000000 {
				msg, _ := obj["message"].(string)
				return nil, fmt.Errorf("Doubao TTS error code=%d message=%s", code, msg)
			}
		}
	}

	if mp3.Len() == 0 {
		preview := string(body)
		if len(preview) > 300 {
			preview = preview[:300]
		}
		return nil, fmt.Errorf("Doubao TTS returned no audio data: %s", preview)
	}
	return mp3.Bytes(), nil
}

// SynthesizeCached checks data/tts-cache first before calling Doubao TTS.
func SynthesizeCached(ctx context.Context, cacheDir string, cfg TTSConfig, spec VoiceSpec, text string) ([]byte, bool, error) {
	key := CacheKey(cfg, spec, text)
	file := filepath.Join(cacheDir, key+".mp3")
	if data, err := os.ReadFile(file); err == nil && len(data) > 0 {
		return data, true, nil
	}
	mp3, err := Synthesize(ctx, cfg, spec, text)
	if err != nil {
		return nil, false, err
	}
	if cacheDir != "" {
		if err := os.MkdirAll(cacheDir, 0o755); err == nil {
			_ = os.WriteFile(file, mp3, 0o644)
		}
	}
	return mp3, false, nil
}
