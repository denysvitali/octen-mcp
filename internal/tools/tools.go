// Package tools registers the Octen-backed MCP tools.
package tools

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denysvitali/octen-mcp/internal/octen"
)

// filters are the web-result options shared by most search endpoints.
type filters struct {
	IncludeDomains []string `json:"include_domains,omitempty" jsonschema:"only return results from these domains"`
	ExcludeDomains []string `json:"exclude_domains,omitempty" jsonschema:"never return results from these domains"`
	TimeRange      string   `json:"time_range,omitempty" jsonschema:"day, week, month or year"`
	StartTime      string   `json:"start_time,omitempty" jsonschema:"ISO 8601 lower bound; overrides time_range"`
	EndTime        string   `json:"end_time,omitempty" jsonschema:"ISO 8601 upper bound; overrides time_range"`
	Language       []string `json:"language,omitempty" jsonschema:"restrict to these ISO 639-1 languages (e.g. en)"`
	FullContent    bool     `json:"full_content,omitempty" jsonschema:"include full page content, not just highlights (may cost extra)"`
}

func (f *filters) body() body {
	b := body{}
	b.set("include_domains", f.IncludeDomains)
	b.set("exclude_domains", f.ExcludeDomains)
	b.set("time_range", f.TimeRange)
	b.set("start_time", f.StartTime)
	b.set("end_time", f.EndTime)
	b.set("language", f.Language)
	if f.FullContent {
		b["full_content"] = body{"enable": true}
	}
	return b
}

type searchIn struct {
	filters

	Query   string `json:"query" jsonschema:"search query; supports site:, -site:, before:/after:YYYY-MM-DD, \"phrase\", OR"`
	Count   int    `json:"count,omitempty" jsonschema:"number of results, 1-100 (default 5)"`
	Premier bool   `json:"premier,omitempty" jsonschema:"deeper retrieval and reranking for hard-to-find facts; slower and pricier"`
}

type broadIn struct {
	filters

	Query      string `json:"query" jsonschema:"question to decompose into sub-queries"`
	MaxQueries int    `json:"max_queries,omitempty" jsonschema:"max sub-queries, 1-30 (default 5)"`
	Count      int    `json:"count,omitempty" jsonschema:"results per sub-query, 1-100 (default 5)"`
}

type newsIn struct {
	filters

	Query string `json:"query" jsonschema:"news query"`
	Count int    `json:"count,omitempty" jsonschema:"number of articles, 1-100 (default 5)"`
}

type businessIn struct {
	filters

	Query    string `json:"query" jsonschema:"company, person or business question"`
	Count    int    `json:"count,omitempty" jsonschema:"number of web results, 1-100 (default 5)"`
	Entities int    `json:"entities,omitempty" jsonschema:"max company/person cards, 1-20 (default 2)"`
}

type placeIn struct {
	Query     string   `json:"query" jsonschema:"what to look for, e.g. coffee shops"`
	Latitude  *float64 `json:"latitude,omitempty" jsonschema:"search around this point (with longitude)"`
	Longitude *float64 `json:"longitude,omitempty" jsonschema:"search around this point (with latitude)"`
	Radius    int      `json:"radius,omitempty" jsonschema:"max distance in meters, 1-50000; needs coordinates"`
	City      string   `json:"city,omitempty" jsonschema:"approximate user city when coordinates are unknown"`
	Country   string   `json:"country,omitempty" jsonschema:"approximate user country (ISO 3166-1 alpha-2)"`
	Count     int      `json:"count,omitempty" jsonschema:"max place cards, 1-20 (default 5)"`
}

type imageIn struct {
	Query          string   `json:"query,omitempty" jsonschema:"text query (or use image_url)"`
	ImageURL       string   `json:"image_url,omitempty" jsonschema:"public URL of a reference image to find similar ones"`
	Count          int      `json:"count,omitempty" jsonschema:"number of images, 1-10 (default 5)"`
	IncludeDomains []string `json:"include_domains,omitempty" jsonschema:"only images from these source domains"`
	ExcludeDomains []string `json:"exclude_domains,omitempty" jsonschema:"never images from these source domains"`
}

type extractIn struct {
	URLs        []string `json:"urls" jsonschema:"1-20 URLs to fetch"`
	Query       string   `json:"query,omitempty" jsonschema:"return only highlights relevant to this instead of the full page"`
	Mode        string   `json:"mode,omitempty" jsonschema:"standard (default, fast), advanced (hard-to-reach pages) or auto"`
	Format      string   `json:"format,omitempty" jsonschema:"markdown (default) or text"`
	MaxAge      int      `json:"max_age_seconds,omitempty" jsonschema:"re-fetch if cached copy is older (min 300, default 86400)"`
	IncludeLink bool     `json:"include_links,omitempty" jsonschema:"also return links found on each page"`
}

// Register adds all tools to the server.
func Register(s *mcp.Server, c *octen.Client) {
	h := handlers{c}
	addTool(s, "search", "Search the live web; returns ranked pages with highlights.", h.search)
	addTool(s, "broad_search", "Split a question into sub-queries and search them all at once; results grouped per sub-query. For comparisons and surveys.", h.broad)
	addTool(s, "news_search", "Search live news; returns articles plus storylines grouping related coverage.", h.news)
	addTool(s, "business_search", "Look up companies and people; returns entity cards (profile, financials, key people) plus sources.", h.business)
	addTool(s, "place_search", "Find places near a point or in a city; returns cards with address, hours, phone, rating.", h.place)
	addTool(s, "image_search", "Find images on the web by text query or by a reference image URL.", h.image)
	addTool(s, "extract", "Fetch URLs as clean markdown/text. Failed URLs come back with status=failed.", h.extract)
}

// keyType is the discriminator field of image inputs and user locations.
const keyType = "type"

type handlers struct{ c *octen.Client }

func (h handlers) search(ctx context.Context, in *searchIn) (any, error) {
	b := in.body()
	b.set("query", in.Query)
	b.set("count", in.Count)
	path := "search"
	if in.Premier {
		path = "search-premier"
	}
	return h.call(ctx, path, b)
}

func (h handlers) broad(ctx context.Context, in *broadIn) (any, error) {
	opts := in.body()
	opts.set("count", in.Count)
	b := body{"query": in.Query}
	b.set("max_queries", in.MaxQueries)
	b.set("search_options", opts)
	return h.call(ctx, "broad-search", b)
}

func (h handlers) news(ctx context.Context, in *newsIn) (any, error) {
	b := in.body()
	b.set("query", in.Query)
	b.set("count", in.Count)
	return h.call(ctx, "news-search", b)
}

func (h handlers) business(ctx context.Context, in *businessIn) (any, error) {
	b := in.body()
	b.set("query", in.Query)
	b.set("count", in.Count)
	if in.Entities > 0 {
		b["entities"] = body{"count": in.Entities}
	}
	return h.call(ctx, "business-search", b)
}

func (h handlers) place(ctx context.Context, in *placeIn) (any, error) {
	if (in.Latitude == nil) != (in.Longitude == nil) {
		return nil, errors.New("latitude and longitude must be given together")
	}
	b := body{"query": in.Query}
	b.set("latitude", in.Latitude)
	b.set("longitude", in.Longitude)
	b.set("radius", in.Radius)
	if in.Count > 0 {
		b["places"] = body{"count": in.Count}
	}
	if in.City != "" || in.Country != "" {
		loc := body{keyType: "approximate"}
		loc.set("city", in.City)
		loc.set("country", in.Country)
		b["user_location"] = loc
	}
	return h.call(ctx, "place-search", b)
}

func (h handlers) image(ctx context.Context, in *imageIn) (any, error) {
	var input body
	switch {
	case in.Query != "" && in.ImageURL != "":
		return nil, errors.New("give either query or image_url, not both")
	case in.Query != "":
		input = body{keyType: "text", "data": in.Query}
	case in.ImageURL != "":
		input = body{keyType: "image", "url": in.ImageURL}
	default:
		return nil, errors.New("query or image_url is required")
	}
	b := body{"inputs": []body{input}}
	b.set("count", in.Count)
	b.set("include_domains", in.IncludeDomains)
	b.set("exclude_domains", in.ExcludeDomains)
	return h.call(ctx, "image-search", b)
}

func (h handlers) extract(ctx context.Context, in *extractIn) (any, error) {
	if len(in.URLs) == 0 {
		return nil, errors.New("urls is required")
	}
	b := body{"urls": in.URLs}
	b.set("query", in.Query)
	b.set("mode", in.Mode)
	b.set("format", in.Format)
	b.set("max_age_seconds", in.MaxAge)
	if in.IncludeLink {
		b["include_links"] = body{}
	}
	return h.call(ctx, "extract", b)
}

// call posts to the API and returns the shaped payload.
func (h handlers) call(ctx context.Context, path string, b body) (any, error) {
	resp, err := h.c.Post(ctx, path, b)
	if err != nil {
		return nil, err
	}
	return octen.Shape(resp), nil
}

// addTool registers a handler, hiding the MCP closure boilerplate.
func addTool[T any](s *mcp.Server, name, desc string, h func(context.Context, *T) (any, error)) {
	ann := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(true)}
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc, Annotations: ann},
		func(ctx context.Context, _ *mcp.CallToolRequest, in T) (*mcp.CallToolResult, any, error) {
			out, err := h(ctx, &in)
			if err != nil {
				return nil, nil, err
			}
			b, err := json.Marshal(out)
			if err != nil {
				return nil, nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
		})
}
