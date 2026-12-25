package viz

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHubStaticRoutes(t *testing.T) {
	h := NewHub().Handler()
	routes := []struct {
		path   string
		ct     string
		needle string
	}{
		{"/", "text/html", "vehicleSkin"},
		{"/3d", "text/html", "bunker_model.js"},
		{"/audio.js", "application/javascript", "SlingoAudio"},
		{"/gamepad.js", "application/javascript", "Gamepad"},
		{"/chatter_lines.js", "application/javascript", "CHATTER"},
		{"/chatter.js", "application/javascript", "Chatter"},
		{"/battlefield.js", "application/javascript", "Battlefield"},
		{"/catapult_model.js", "application/javascript", "CatapultModel"},
		{"/bunker_model.js", "application/javascript", "BunkerModel"},
	}

	for _, rt := range routes {
		req := httptest.NewRequest(http.MethodGet, rt.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", rt.path, rec.Code)
		}
		gotCT := rec.Header().Get("Content-Type")
		if !strings.Contains(gotCT, rt.ct) {
			t.Fatalf("GET %s Content-Type = %q, want substring %q", rt.path, gotCT, rt.ct)
		}
		body := rec.Body.String()
		if len(body) < 128 {
			t.Fatalf("GET %s body unexpectedly short (%d bytes)", rt.path, len(body))
		}
		if !strings.Contains(body, rt.needle) {
			t.Fatalf("GET %s body missing expected token %q", rt.path, rt.needle)
		}
	}
}
