// Package getyoutubetranscript is a small client for the GetYouTubeTranscript
// REST API (https://getyoutubetranscript.com).
//
// Create a Client with New and an API key, then call its methods. Every call
// takes a context.Context. Failed calls return an *APIError.
package getyoutubetranscript

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the API base URL used when WithBaseURL is not given.
const DefaultBaseURL = "https://getyoutubetranscript.com/api/v1"

// Version is the version of this library, sent in the User-Agent header.
const Version = "0.2.1"

// Client calls the GetYouTubeTranscript API. Use New to create one. A Client
// is safe for concurrent use.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets the *http.Client used for requests. Use it to set
// timeouts, proxies or a custom transport.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.http = hc
		}
	}
}

// WithBaseURL overrides the API base URL (for tests or a proxy). A trailing
// slash is ignored.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// New returns a Client that authenticates with the given API key.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// envelope is the JSON wrapper around every successful answer.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Job     *Job            `json:"job"`
}

// get sends a GET request and decodes data into out.
func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := c.baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

// postJSON sends a JSON POST request and decodes data into out.
func (c *Client) postJSON(ctx context.Context, path string, body any, headers map[string]string, out any) error {
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(string(buf)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return c.do(req, out)
}

// do is for endpoints that always answer with data: a 2xx with no data is an
// error rather than a zero-valued result.
func (c *Client) do(req *http.Request, out any) error {
	env, err := c.doEnvelope(req, out)
	if err != nil {
		return err
	}
	if out != nil && noData(env) {
		return errNoData
	}
	return nil
}

var errNoData = errors.New("getyoutubetranscript: response had no data")

// maxResponseBytes caps how much of a response body is read.
var maxResponseBytes int64 = 64 << 20

// maxRetryAfter caps a parsed Retry-After value.
const maxRetryAfter = 24 * time.Hour

// doEnvelope runs the request, maps non-2xx answers to *APIError and decodes
// data into out. It returns the parsed envelope so callers can read the job.
func (c *Client) doEnvelope(req *http.Request, out any) (*envelope, error) {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "getyoutubetranscript-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxResponseBytes {
		return nil, fmt.Errorf("getyoutubetranscript: response too large (over %d bytes)", maxResponseBytes)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, newAPIError(resp, body)
	}

	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("getyoutubetranscript: decoding response: %w", err)
	}
	// A 202 from the transcript endpoints carries a job and data: null.
	if out != nil && len(env.Data) > 0 && string(env.Data) != "null" {
		if err := json.Unmarshal(env.Data, out); err != nil {
			return nil, fmt.Errorf("getyoutubetranscript: decoding data: %w", err)
		}
	}
	return &env, nil
}

// newAPIError builds an *APIError from a non-2xx answer. A body that is not
// the API's JSON error shape (for example a gateway page) still yields an
// error with Status set.
func newAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{Status: resp.StatusCode}
	var raw struct {
		Code             string `json:"code"`
		Message          string `json:"message"`
		CreditsRequired  int    `json:"credits_required"`
		CreditsLeft      *int   `json:"creditsLeft"`
		TopupCreditsLeft *int   `json:"topupCreditsLeft"`
		UpgradeURL       string `json:"upgradeUrl"`
		Job              *Job   `json:"job"`
	}
	if json.Unmarshal(body, &raw) == nil {
		e.Code, e.Message, e.UpgradeURL, e.Job = raw.Code, raw.Message, raw.UpgradeURL, raw.Job
		e.CreditsRequired = raw.CreditsRequired
		if raw.CreditsLeft != nil {
			e.CreditsLeft = *raw.CreditsLeft
		}
		if raw.TopupCreditsLeft != nil {
			e.TopupCreditsLeft = *raw.TopupCreditsLeft
		}
	}
	if e.Message == "" {
		e.Message = http.StatusText(resp.StatusCode)
	}
	e.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
	return e
}

// errMissing is returned before any request when a required argument is empty.
func errMissing(name string) error {
	return errors.New("getyoutubetranscript: " + name + " is required")
}

// parseRetryAfter reads a Retry-After header, either seconds or an HTTP date.
// Bad, negative or past values give zero; huge values are capped at 24 hours.
func parseRetryAfter(h string, now time.Time) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if h[0] >= '0' && h[0] <= '9' {
		digits := true
		for _, r := range h {
			if r < '0' || r > '9' {
				digits = false
				break
			}
		}
		if !digits {
			return 0
		}
		if len(h) > 9 {
			return maxRetryAfter
		}
		secs, _ := strconv.Atoi(h)
		return min(time.Duration(secs)*time.Second, maxRetryAfter)
	}
	if t, err := http.ParseTime(h); err == nil {
		if d := t.Sub(now); d > 0 {
			return min(d, maxRetryAfter)
		}
	}
	return 0
}
