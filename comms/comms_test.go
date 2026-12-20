package comms

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSplitJSONObjects(t *testing.T) {
	raw := []byte(`{"code":0,"data":"SGVsbG8="}{"code":20000000,"message":"ok"}`)
	objs, err := SplitJSONObjects(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(objs) != 2 {
		t.Fatalf("expected 2 objects, got %d", len(objs))
	}
	if objs[0]["data"] != "SGVsbG8=" {
		t.Fatalf("unexpected first object data: %v", objs[0]["data"])
	}
}

func TestParseRepliesLockedAndOpen(t *testing.T) {
	reqLocked := ChatRequest{
		Target: "sniper-1",
		Tanks: []TankBrief{
			{Name: "sniper-1", Archetype: "sniper", Alive: true},
			{Name: "brawler-2", Archetype: "brawler", Alive: true},
		},
	}
	res := parseReplies("```json\n{\"replies\":[{\"tank\":\"brawler-2\",\"text\":\"风偏修正完毕。\"}]}\n```", reqLocked)
	if len(res.Replies) != 1 || res.Replies[0].Tank != "sniper-1" {
		t.Fatalf("locked mode should enforce target tank, got %+v", res.Replies)
	}

	reqOpen := ChatRequest{
		Target: "",
		Tanks: []TankBrief{
			{Name: "sniper-1", Archetype: "sniper", Alive: true},
			{Name: "dodger-2", Archetype: "dodger", Alive: true},
		},
	}
	resOpen := parseReplies(`{"replies":[{"tank":"dodger-2","text":"打不着！"},{"tank":"sniper-1","text":"别吵我算风偏。"}]}`, reqOpen)
	if len(resOpen.Replies) != 2 || resOpen.Replies[0].Tank != "dodger-2" || resOpen.Replies[1].Tank != "sniper-1" {
		t.Fatalf("open mode unexpected replies: %+v", resOpen.Replies)
	}
}

func TestHandlerStatusAndGuards(t *testing.T) {
	h := NewHandler(t.TempDir())
	mux := http.NewServeMux()
	h.RegisterRoutes(func(p string, fn http.HandlerFunc) { mux.HandleFunc(p, fn) })

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/comms/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 status, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid status json: %v", err)
	}

	// Path traversal guard on /voices/
	rec2 := httptest.NewRecorder()
	h.handleVoices(rec2, httptest.NewRequest(http.MethodGet, "/voices/../comms.config.json", nil))
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for traversal path, got %d", rec2.Code)
	}
}
