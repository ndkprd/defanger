package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testMux builds the same mux as Start() without binding a port.
func testMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api", handleAPI)
	mux.HandleFunc("GET /{$}", handleUI)
	return mux
}

func request(t *testing.T, h http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, target, nil))
	return w
}

// ── /api happy paths ──────────────────────────────────────────────────────────

func TestAPI_Happy(t *testing.T) {
	tests := []struct {
		name        string
		q           string
		wantStatus  int
		wantDefanged string
		wantType    string
	}{
		{"ipv4", "1.1.1.1", 200, "1[.]1[.]1[.]1", "ip"},
		{"https url", "https://evil.example.com/path", 200, "hxxps://evil[.]example[.]com/path", "url"},
		{"http url", "http://example.com", 200, "hxxp://example[.]com", "url"},
		{"bare domain", "example.com", 200, "example[.]com", "url"},
		{"ipv4 private", "192.168.1.1", 200, "192[.]168[.]1[.]1", "ip"},
		{"url with port", "https://example.com:8080", 200, "hxxps://example[.]com:8080", "url"},
		{"url path dots preserved", "https://example.com/api/v1.0", 200, "hxxps://example[.]com/api/v1.0", "url"},
	}

	h := testMux()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := request(t, h, "GET", "/api?q="+tc.q)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", w.Code, tc.wantStatus, w.Body)
			}

			var got map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON: %v\nbody: %s", err, w.Body)
			}
			if got["defanged"] != tc.wantDefanged {
				t.Errorf("defanged = %q, want %q", got["defanged"], tc.wantDefanged)
			}
			if got["type"] != tc.wantType {
				t.Errorf("type = %q, want %q", got["type"], tc.wantType)
			}
		})
	}
}

func TestAPI_ResponseShape(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/api?q=1.1.1.1")

	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	for _, field := range []string{"input", "defanged", "type"} {
		if _, ok := got[field]; !ok {
			t.Errorf("response missing field %q", field)
		}
	}
	if got["input"] != "1.1.1.1" {
		t.Errorf("input field = %q, want %q", got["input"], "1.1.1.1")
	}
}

func TestAPI_MultipleQ(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/api?q=1.1.1.1&q=https://evil.example.com")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body)
	}

	var got []map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\nbody: %s", err, w.Body)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0]["defanged"] != "1[.]1[.]1[.]1" {
		t.Errorf("[0].defanged = %q, want %q", got[0]["defanged"], "1[.]1[.]1[.]1")
	}
	if got[1]["defanged"] != "hxxps://evil[.]example[.]com" {
		t.Errorf("[1].defanged = %q, want %q", got[1]["defanged"], "hxxps://evil[.]example[.]com")
	}
}

func TestAPI_MultipleQ_EmptyFiltered(t *testing.T) {
	h := testMux()
	// middle empty q is filtered; still two valid entries → array
	w := request(t, h, "GET", "/api?q=1.1.1.1&q=&q=example.com")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body)
	}
	var got []map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
}

// ── /api unhappy paths ────────────────────────────────────────────────────────

func TestAPI_MissingQ(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/api")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}

	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["error"] != "missing q param" {
		t.Errorf("error = %q, want %q", got["error"], "missing q param")
	}
}

func TestAPI_EmptyQ(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/api?q=")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}

	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["error"] != "missing q param" {
		t.Errorf("error = %q, want %q", got["error"], "missing q param")
	}
}

// All /api responses must be application/json regardless of status code.
func TestAPI_ContentType(t *testing.T) {
	h := testMux()

	cases := []string{"/api?q=1.1.1.1", "/api", "/api?q="}
	for _, path := range cases {
		w := request(t, h, "GET", path)
		ct := w.Header().Get("Content-Type")
		if !strings.HasPrefix(ct, "application/json") {
			t.Errorf("GET %s: Content-Type = %q, want application/json", path, ct)
		}
	}
}

// ── / UI ──────────────────────────────────────────────────────────────────────

func TestUI_Response(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
}

func TestUI_ContainsInput(t *testing.T) {
	h := testMux()
	w := request(t, h, "GET", "/")
	body := w.Body.String()

	if !strings.Contains(body, "<textarea") {
		t.Error("UI HTML missing <textarea element")
	}
	if !strings.Contains(body, "/api") {
		t.Error("UI HTML missing reference to /api")
	}
}

// ── routing — 404 ─────────────────────────────────────────────────────────────

func TestRouting_NotFound(t *testing.T) {
	h := testMux()

	paths := []string{
		"/unknown",
		"/api/",       // trailing slash — not same as /api
		"/api/extra",  // sub-path of /api
		"/favicon.ico",
		"/robots.txt",
	}
	for _, p := range paths {
		w := request(t, h, "GET", p)
		if w.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", p, w.Code)
		}
	}
}

// ── routing — 405 ─────────────────────────────────────────────────────────────

// Go 1.22 ServeMux returns 405 automatically when method does not match
// a registered method-specific pattern.
func TestRouting_MethodNotAllowed(t *testing.T) {
	h := testMux()

	cases := []struct{ method, path string }{
		{"POST", "/api"},
		{"PUT", "/api"},
		{"DELETE", "/api"},
		{"PATCH", "/api"},
		{"POST", "/"},
		{"PUT", "/"},
		{"DELETE", "/"},
	}
	for _, tc := range cases {
		w := request(t, h, tc.method, tc.path)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: status = %d, want 405", tc.method, tc.path, w.Code)
		}
	}
}
