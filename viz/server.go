package viz

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"

	"slingo/core"
	"slingo/web"
)

// Recorder writes FrameSnapshots as newline-delimited JSON (.jsonl).
type Recorder struct {
	mu   sync.Mutex
	file *os.File
	w    *bufio.Writer
}

func NewRecorder(path string) (*Recorder, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	return &Recorder{
		file: f,
		w:    bufio.NewWriterSize(f, 64*1024),
	}, nil
}

func (r *Recorder) Write(snap core.FrameSnapshot) error {
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := r.w.Write(data); err != nil {
		return err
	}
	return r.w.WriteByte('\n')
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	err1 := r.w.Flush()
	err2 := r.file.Close()
	r.file = nil
	if err1 != nil {
		return err1
	}
	return err2
}

type sseEvent struct {
	event string
	data  []byte
}

// Hub caches battle frames and streams them over SSE + serves the embedded 2D/3D viewers.
type Hub struct {
	mu           sync.RWMutex
	history      [][]byte
	pausePayload []byte
	clients      map[chan sseEvent]struct{}
	extra        map[string]http.HandlerFunc
	srv          *http.Server
	addr         string
}

func NewHub() *Hub {
	return &Hub{
		history: make([][]byte, 0, 512),
		clients: make(map[chan sseEvent]struct{}),
		extra:   make(map[string]http.HandlerFunc),
	}
}

func (h *Hub) RegisterHandler(pattern string, handler http.HandlerFunc) {
	h.mu.Lock()
	h.extra[pattern] = handler
	h.mu.Unlock()
}

// Reset clears cached frame history and notifies all connected SSE clients that a new match is starting.
func (h *Hub) Reset(meta any) {
	data, err := json.Marshal(meta)
	if err != nil {
		data = []byte("{}")
	}
	ev := sseEvent{event: "reset", data: data}
	h.mu.Lock()
	h.history = h.history[:0]
	h.pausePayload = nil
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
			// Drain one stale frame so reset notification has priority
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- ev:
			default:
			}
		}
	}
	h.mu.Unlock()
}

// PublishPause stores the current match pause state and broadcasts it to all SSE clients.
func (h *Hub) PublishPause(meta any) {
	data, err := json.Marshal(meta)
	if err != nil {
		data = []byte("{}")
	}
	ev := sseEvent{event: "pause", data: data}
	h.mu.Lock()
	h.pausePayload = data
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
			// Drain one stale frame so pause/resume notification has priority
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- ev:
			default:
			}
		}
	}
	h.mu.Unlock()
}

func (h *Hub) Publish(snap core.FrameSnapshot) {
	data, err := json.Marshal(snap)
	if err != nil {
		return
	}
	ev := sseEvent{data: data}
	h.mu.Lock()
	h.history = append(h.history, data)
	for ch := range h.clients {
		select {
		case ch <- ev:
		default:
			// Drop frame for slow client to never block simulation
		}
	}
	h.mu.Unlock()
}

func (h *Hub) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/3d", h.handle3D)
	mux.HandleFunc("/audio.js", h.handleAudioJS)
	mux.HandleFunc("/gamepad.js", h.handleGamepadJS)
	mux.HandleFunc("/chatter_lines.js", h.handleChatterLinesJS)
	mux.HandleFunc("/chatter.js", h.handleChatterJS)
	mux.HandleFunc("/battlefield.js", h.handleBattlefieldJS)
	mux.HandleFunc("/catapult_model.js", h.handleCatapultModelJS)
	mux.HandleFunc("/bunker_model.js", h.handleBunkerModelJS)
	mux.HandleFunc("/api/events", h.handleSSE)
	mux.HandleFunc("/api/replay", h.handleReplay)
	h.mu.RLock()
	for pattern, fn := range h.extra {
		mux.HandleFunc(pattern, fn)
	}
	h.mu.RUnlock()
	return mux
}

func (h *Hub) Start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	h.addr = ln.Addr().String()
	h.srv = &http.Server{Handler: h.Handler()}
	go func() {
		_ = h.srv.Serve(ln)
	}()
	return nil
}

func (h *Hub) Addr() string {
	return h.addr
}

func (h *Hub) Shutdown(ctx context.Context) error {
	if h.srv == nil {
		return nil
	}
	return h.srv.Shutdown(ctx)
}

func (h *Hub) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	data, err := web.FS.ReadFile("index.html")
	if err != nil {
		http.Error(w, "viewer unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handle3D(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("viewer3d.html")
	if err != nil {
		http.Error(w, "3d viewer unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleAudioJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("audio.js")
	if err != nil {
		http.Error(w, "audio module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleGamepadJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("gamepad.js")
	if err != nil {
		http.Error(w, "gamepad module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleChatterLinesJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("chatter_lines.js")
	if err != nil {
		http.Error(w, "chatter lines module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleChatterJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("chatter.js")
	if err != nil {
		http.Error(w, "chatter module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleBattlefieldJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("battlefield.js")
	if err != nil {
		http.Error(w, "battlefield module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleCatapultModelJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("catapult_model.js")
	if err != nil {
		http.Error(w, "catapult model module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleBunkerModelJS(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("bunker_model.js")
	if err != nil {
		http.Error(w, "bunker model module unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *Hub) handleReplay(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	frames := make([][]byte, len(h.history))
	copy(frames, h.history)
	h.mu.RUnlock()

	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="slingo_replay.jsonl"`)
	for _, f := range frames {
		_, _ = w.Write(f)
		_, _ = w.Write([]byte{'\n'})
	}
}

func (h *Hub) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan sseEvent, 256)

	h.mu.Lock()
	snapshotHistory := make([][]byte, len(h.history))
	copy(snapshotHistory, h.history)
	var pauseSnap []byte
	if len(h.pausePayload) > 0 {
		pauseSnap = append([]byte(nil), h.pausePayload...)
	}
	h.clients[ch] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, ch)
		h.mu.Unlock()
	}()

	// Send existing history first so late viewers see the whole match
	for _, frame := range snapshotHistory {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", frame); err != nil {
			return
		}
	}
	if len(pauseSnap) > 0 {
		if _, err := fmt.Fprintf(w, "event: pause\ndata: %s\n\n", pauseSnap); err != nil {
			return
		}
	}
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-ch:
			if ev.event != "" {
				if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.event, ev.data); err != nil {
					return
				}
			} else {
				if _, err := fmt.Fprintf(w, "data: %s\n\n", ev.data); err != nil {
					return
				}
			}
			flusher.Flush()
		}
	}
}
