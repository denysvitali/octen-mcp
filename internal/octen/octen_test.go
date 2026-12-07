package octen

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "k" || r.Method != http.MethodPost {
			t.Errorf("bad request: %s key=%q", r.Method, r.Header.Get("X-Api-Key"))
		}
		switch r.URL.Path {
		case "/base/search":
			var in map[string]any
			_ = json.NewDecoder(r.Body).Decode(&in)
			if in["query"] != "q" {
				t.Errorf("body: %v", in)
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{"results":[]}}`))
		case "/base/embedded":
			_, _ = w.Write([]byte(`{"code":403,"msg":"Insufficient balance","request_id":"r1"}`)) // HTTP 200, code 403
		case "/base/http":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":401,"msg":"Invalid API Key","request_id":"r2"}`))
		default:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("<html>"))
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/base/", "k", "test", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if _, err := c.Post(ctx, "search", map[string]any{"query": "q"}); err != nil {
		t.Fatalf("ok case: %v", err)
	}
	var apiErr *APIError
	if _, err := c.Post(ctx, "embedded", nil); !errors.As(err, &apiErr) || apiErr.Code != 403 || apiErr.RequestID != "r1" {
		t.Errorf("embedded code: %v", err)
	}
	if _, err := c.Post(ctx, "http", nil); !errors.As(err, &apiErr) || apiErr.Code != 401 {
		t.Errorf("http error: %v", err)
	}
	if _, err := c.Post(ctx, "bad", nil); !errors.As(err, &apiErr) || apiErr.Code != 502 {
		t.Errorf("non-json: %v", err)
	}
}

func TestShape(t *testing.T) {
	out := Shape(map[string]any{
		"code": 0.0, "request_id": "r",
		"data": map[string]any{"results": []any{map[string]any{"url": "u", "favicon": "f", "x": nil}}},
		"meta": map[string]any{"warning": "careful", "latency": 1.0},
	})
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"results":[{"url":"u"}],"warning":"careful"}`; string(b) != want {
		t.Errorf("Shape = %s, want %s", b, want)
	}
}

func TestNewValidates(t *testing.T) {
	for _, u := range []string{"", "ftp://x", "not a url", "https://"} {
		if _, err := New(u, "k", "", time.Second); err == nil {
			t.Errorf("New(%q) expected error", u)
		}
	}
	if _, err := New(DefaultBaseURL, "", "", time.Second); err == nil {
		t.Error("missing key should error")
	}
}
