package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"slingo/comms"
)

type corpusFile struct {
	Voices map[string]struct {
		Label      string  `json:"label"`
		Speaker    string  `json:"speaker"`
		SpeechRate int     `json:"speechRate"`
		Pitch      float64 `json:"pitch"`
	} `json:"voices"`
	Lines map[string]map[string][]string `json:"lines"`
}

type manifestFile struct {
	Voices map[string]map[string]string `json:"voices"`
}

type job struct {
	archetype string
	label     string
	text      string
	file      string
	spec      comms.VoiceSpec
}

func loadCorpus(path string) (corpusFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return corpusFile{}, err
	}
	s := string(raw)
	start := strings.Index(s, "/*DATA_START*/")
	end := strings.Index(s, "/*DATA_END*/")
	if start < 0 || end <= start {
		return corpusFile{}, fmt.Errorf("DATA_START / DATA_END markers not found in %s", path)
	}
	jsonStr := strings.TrimSpace(s[start+len("/*DATA_START*/") : end])
	var c corpusFile
	if err := json.Unmarshal([]byte(jsonStr), &c); err != nil {
		return corpusFile{}, fmt.Errorf("parse corpus JSON: %w", err)
	}
	return c, nil
}

func main() {
	onlyFlag := flag.String("only", "", "comma-separated archetypes to synthesize (e.g. sniper,brawler)")
	dry := flag.Bool("dry", false, "print counts without calling Doubao TTS")
	force := flag.Bool("force", false, "re-synthesize even if mp3 already exists")
	prune := flag.Bool("prune", false, "remove stale mp3 files in data/voices")
	concurrency := flag.Int("concurrency", 4, "parallel TTS workers")
	flag.Parse()

	corpus, err := loadCorpus(filepath.Join("web", "chatter_lines.js"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	cfg := comms.LoadConfig(".")
	outDir := filepath.Join("data", "voices")
	manifestPath := filepath.Join(outDir, "manifest.json")

	onlySet := map[string]bool{}
	if strings.TrimSpace(*onlyFlag) != "" {
		for _, part := range strings.Split(*onlyFlag, ",") {
			p := strings.ToLower(strings.TrimSpace(part))
			if p != "" {
				onlySet[p] = true
			}
		}
	}

	existingManifest := manifestFile{Voices: map[string]map[string]string{}}
	if raw, err := os.ReadFile(manifestPath); err == nil {
		_ = json.Unmarshal(raw, &existingManifest)
		if existingManifest.Voices == nil {
			existingManifest.Voices = map[string]map[string]string{}
		}
	}

	nextManifest := manifestFile{Voices: map[string]map[string]string{}}
	var todo []job
	totalLines := 0

	for archetype, events := range corpus.Lines {
		nextManifest.Voices[archetype] = map[string]string{}
		vMeta := corpus.Voices[archetype]
		seen := map[string]bool{}
		for _, list := range events {
			for _, text := range list {
				text = strings.TrimSpace(text)
				if text == "" || seen[text] {
					continue
				}
				seen[text] = true
				totalLines++

				rate := vMeta.SpeechRate
				spec := cfg.ResolveVoice(archetype, vMeta.Speaker, &rate)
				hash := comms.CacheKey(cfg.TTS, spec, text)[:12]
				fname := fmt.Sprintf("%s-%s.mp3", archetype, hash)
				fullPath := filepath.Join(outDir, fname)

				selected := len(onlySet) == 0 || onlySet[archetype]
				_, existsErr := os.Stat(fullPath)
				exists := existsErr == nil

				if selected && (*force || !exists) {
					todo = append(todo, job{
						archetype: archetype,
						label:     vMeta.Label,
						text:      text,
						file:      fname,
						spec:      spec,
					})
					nextManifest.Voices[archetype][text] = fname
				} else if exists {
					nextManifest.Voices[archetype][text] = fname
				} else if old, ok := existingManifest.Voices[archetype][text]; ok {
					nextManifest.Voices[archetype][text] = old
				}
			}
		}
	}

	totalChars := 0
	for _, j := range todo {
		totalChars += len([]rune(j.text))
	}
	fmt.Printf("精简预生成语料共 %d 句，本次需要合成 %d 句（约 %d 字）\n", totalLines, len(todo), totalChars)
	if *dry {
		return
	}
	if len(todo) == 0 {
		writeManifest(outDir, manifestPath, nextManifest, *prune)
		fmt.Println("全部音频已存在，manifest.json 已更新。")
		return
	}
	if strings.TrimSpace(cfg.TTS.APIKey) == "" {
		fmt.Fprintln(os.Stderr, "错误: 缺少豆包 TTS API Key（请复制 comms.config.example.json 为 comms.config.json 并填写 tts.apiKey，或设置 DOUBAO_TTS_API_KEY）")
		os.Exit(1)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir %s failed: %v\n", outDir, err)
		os.Exit(1)
	}

	workers := *concurrency
	if workers < 1 {
		workers = 1
	}
	ch := make(chan job, len(todo))
	for _, j := range todo {
		ch <- j
	}
	close(ch)

	var mu sync.Mutex
	done, failed := 0, 0
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				var mp3 []byte
				var synthErr error
				for attempt := 0; attempt < 3; attempt++ {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					mp3, synthErr = comms.Synthesize(ctx, cfg.TTS, j.spec, j.text)
					cancel()
					if synthErr == nil {
						break
					}
					time.Sleep(time.Duration(attempt+1) * 800 * time.Millisecond)
				}
				mu.Lock()
				if synthErr != nil {
					failed++
					delete(nextManifest.Voices[j.archetype], j.text)
					fmt.Fprintf(os.Stderr, "✗ [%s] %s\n  %v\n", j.label, j.text, synthErr)
				} else {
					if err := os.WriteFile(filepath.Join(outDir, j.file), mp3, 0o644); err != nil {
						failed++
						delete(nextManifest.Voices[j.archetype], j.text)
						fmt.Fprintf(os.Stderr, "✗ 写入失败 %s: %v\n", j.file, err)
					} else {
						done++
						fmt.Printf("✓ %d/%d [%s] %s\n", done+failed, len(todo), j.label, j.text)
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	writeManifest(outDir, manifestPath, nextManifest, *prune)
	fmt.Printf("完成：成功 %d，失败 %d\n", done, failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func writeManifest(outDir, manifestPath string, m manifestFile, prune bool) {
	_ = os.MkdirAll(outDir, 0o755)
	b, _ := json.MarshalIndent(m, "", " ")
	b = append(b, '\n')
	_ = os.WriteFile(manifestPath, b, 0o644)
	if !prune {
		return
	}
	keep := map[string]bool{}
	for _, lines := range m.Voices {
		for _, f := range lines {
			keep[f] = true
		}
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".mp3") && !keep[e.Name()] {
			_ = os.Remove(filepath.Join(outDir, e.Name()))
			fmt.Printf("删除过期音频 %s\n", e.Name())
		}
	}
}
