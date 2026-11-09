package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

func do(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestChainRunsMiddlewaresInOrder(t *testing.T) {
	var order []string
	mw := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	do(Chain(ok, mw("A"), mw("B")), httptest.NewRequest("GET", "/", nil))
	if strings.Join(order, "") != "AB" {
		t.Fatalf("order = %v, want A then B", order)
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := do(SecurityHeaders(ok), httptest.NewRequest("GET", "/", nil))
	for k, want := range map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Content-Security-Policy": "default-src 'none'",
	} {
		if got := rec.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestCORS(t *testing.T) {
	h := CORS("http://front.test")(ok)

	req := httptest.NewRequest("POST", "/", nil)
	req.Header.Set("Origin", "http://front.test")
	rec := do(h, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://front.test" {
		t.Errorf("allowed origin header = %q", got)
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Error("credentials must not be allowed cross-origin")
	}

	req = httptest.NewRequest("POST", "/", nil)
	req.Header.Set("Origin", "http://evil.test")
	if got := do(h, req).Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("foreign origin got Allow-Origin %q", got)
	}

	req = httptest.NewRequest("OPTIONS", "/", nil)
	req.Header.Set("Origin", "http://front.test")
	if rec := do(h, req); rec.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d, want 204", rec.Code)
	}
}

func TestRequireJSON(t *testing.T) {
	h := RequireJSON(ok)
	cases := []struct {
		method, ct string
		want       int
	}{
		{"GET", "", http.StatusNoContent},
		{"POST", "application/json", http.StatusNoContent},
		{"PUT", "application/json; charset=utf-8", http.StatusNoContent},
		{"POST", "", http.StatusUnsupportedMediaType},
		{"POST", "text/plain", http.StatusUnsupportedMediaType},
		{"POST", "application/x-www-form-urlencoded", http.StatusUnsupportedMediaType},
		{"DELETE", "multipart/form-data", http.StatusUnsupportedMediaType},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "/", nil)
		if c.ct != "" {
			req.Header.Set("Content-Type", c.ct)
		}
		if got := do(h, req).Code; got != c.want {
			t.Errorf("%s %q = %d, want %d", c.method, c.ct, got, c.want)
		}
	}
}

func TestDecodeJSON(t *testing.T) {
	type body struct {
		Name string `json:"name"`
	}
	decode := func(raw string) (body, int) {
		rec := httptest.NewRecorder()
		var b body
		okDecode := DecodeJSON(rec, httptest.NewRequest("POST", "/", strings.NewReader(raw)), &b)
		if okDecode {
			return b, 0
		}
		return b, rec.Code
	}

	if b, code := decode(`{"name":"x"}`); code != 0 || b.Name != "x" {
		t.Errorf("valid body: %+v, code %d", b, code)
	}
	for name, raw := range map[string]string{
		"malformed":     `{"name":`,
		"unknown field": `{"name":"x","admin":true}`,
		"too large":     `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`,
	} {
		if _, code := decode(raw); code != http.StatusBadRequest {
			t.Errorf("%s: code = %d, want 400", name, code)
		}
	}
}

func TestWriteJSONError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSONError(rec, http.StatusConflict, "boom")
	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content-type = %q", ct)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"error":"boom"}` {
		t.Errorf("body = %q", rec.Body.String())
	}
}
