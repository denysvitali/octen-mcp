package tools

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denysvitali/octen-mcp/internal/octen"
)

func TestTools(t *testing.T) {
	var gotPath, gotBody string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotPath, gotBody = r.URL.Path, string(b)
		_, _ = w.Write([]byte(`{"code":0,"data":{"results":[{"url":"u","favicon":"f"}]}}`))
	}))
	defer api.Close()

	oc, err := octen.New(api.URL, "k", "test", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "octen-mcp", Version: "test"}, nil)
	Register(srv, oc)

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()

	tl, err := cs.ListTools(ctx, nil)
	if err != nil || len(tl.Tools) != 7 {
		t.Fatalf("list tools: %d %v", len(tl.Tools), err)
	}

	cases := []struct {
		tool string
		args map[string]any
		path string
		body string
	}{
		{"search", map[string]any{"query": "q"}, "/search", `{"query":"q"}`},
		{
			"search",
			map[string]any{"query": "q", "count": 3, "premier": true, "time_range": "week", "include_domains": []string{"a.com"}, "full_content": true},
			"/search-premier", `{"count":3,"full_content":{"enable":true},"include_domains":["a.com"],"query":"q","time_range":"week"}`,
		},
		{
			"broad_search",
			map[string]any{"query": "q", "max_queries": 3, "count": 2, "language": []string{"en"}},
			"/broad-search", `{"max_queries":3,"query":"q","search_options":{"count":2,"language":["en"]}}`,
		},
		{"news_search", map[string]any{"query": "q", "start_time": "2026-01-01T00:00:00Z"}, "/news-search", `{"query":"q","start_time":"2026-01-01T00:00:00Z"}`},
		{"business_search", map[string]any{"query": "q", "entities": 4}, "/business-search", `{"entities":{"count":4},"query":"q"}`},
		{
			"place_search",
			map[string]any{"query": "q", "latitude": 0, "longitude": 1.5, "radius": 100, "count": 2},
			"/place-search", `{"latitude":0,"longitude":1.5,"places":{"count":2},"query":"q","radius":100}`,
		},
		{
			"place_search",
			map[string]any{"query": "q", "city": "Zurich", "country": "CH"},
			"/place-search", `{"query":"q","user_location":{"city":"Zurich","country":"CH","type":"approximate"}}`,
		},
		{"image_search", map[string]any{"query": "cat", "count": 2}, "/image-search", `{"count":2,"inputs":[{"data":"cat","type":"text"}]}`},
		{"image_search", map[string]any{"image_url": "https://x/i.png"}, "/image-search", `{"inputs":[{"type":"image","url":"https://x/i.png"}]}`},
		{
			"extract",
			map[string]any{"urls": []string{"https://a"}, "mode": "auto", "include_links": true},
			"/extract", `{"include_links":{},"mode":"auto","urls":["https://a"]}`,
		},
	}
	for _, c := range cases {
		gotPath, gotBody = "", ""
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil || res.IsError {
			t.Errorf("%s: %v %+v", c.tool, err, res)
			continue
		}
		if gotPath != c.path || gotBody != c.body {
			t.Errorf("%s: got %s %s\nwant %s %s", c.tool, gotPath, gotBody, c.path, c.body)
		}
		txt := res.Content[0].(*mcp.TextContent).Text
		if !json.Valid([]byte(txt)) || strings.Contains(txt, "favicon") {
			t.Errorf("%s: bad output: %s", c.tool, txt)
		}
	}

	errCases := []struct {
		tool string
		args map[string]any
	}{
		{"place_search", map[string]any{"query": "q", "latitude": 1}},
		{"image_search", map[string]any{}},
		{"image_search", map[string]any{"query": "a", "image_url": "b"}},
		{"extract", map[string]any{"urls": []string{}}},
	}
	for _, c := range errCases {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil || !res.IsError {
			t.Errorf("%s %v: expected tool error, got %v %+v", c.tool, c.args, err, res)
		}
	}
}
