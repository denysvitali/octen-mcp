// Package octen is a minimal client for the Octen search API.
package octen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// DefaultBaseURL is the public Octen API.
const DefaultBaseURL = "https://api.octen.ai"

// maxBody caps response size (full_content / extract can be large).
const maxBody = 32 << 20

// Client talks to the Octen API.
type Client struct {
	baseURL   *url.URL
	http      *http.Client
	apiKey    string
	userAgent string
}

// New builds a client for the given base URL.
func New(baseURL, apiKey, userAgent string, timeout time.Duration) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("invalid base url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("invalid base url %q: need http(s)://host", baseURL)
	}
	if apiKey == "" {
		return nil, errors.New("missing API key: set OCTEN_API_KEY")
	}
	return &Client{baseURL: u, http: &http.Client{Timeout: timeout}, apiKey: apiKey, userAgent: userAgent}, nil
}

// APIError is returned for non-2xx responses or a non-zero `code`.
type APIError struct {
	Code      int
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("octen: %d %s", e.Code, e.Message)
	if e.RequestID != "" {
		s += " (request_id " + e.RequestID + ")"
	}
	return s
}

// Post sends body as JSON to {base}/{path} and returns the decoded response,
// after checking both the HTTP status and the envelope `code` (0 = success).
func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	u := c.baseURL.JoinPath(path)
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Api-Key", c.apiKey)
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("post %s: %w", u.Redacted(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	log.WithFields(log.Fields{"url": u.Redacted(), "status": resp.StatusCode, "took": time.Since(start)}).Debug("octen request")

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if len(raw) > maxBody {
		return nil, fmt.Errorf("response exceeds %d bytes", maxBody)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return nil, &APIError{Code: resp.StatusCode, Message: "non-JSON response: " + snippet(raw)}
	}

	code, _ := out["code"].(float64)
	if resp.StatusCode < 200 || resp.StatusCode > 299 || code != 0 {
		e := &APIError{Code: int(code), Message: str(out["msg"])}
		if e.Code == 0 {
			e.Code = resp.StatusCode
		}
		if e.Message == "" {
			e.Message = http.StatusText(resp.StatusCode)
		}
		e.RequestID = str(out["request_id"])
		return nil, e
	}
	return out, nil
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "…"
	}
	return s
}
