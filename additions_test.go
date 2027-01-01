package getyoutubetranscript

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Fixtures follow the server's own shapes: getCreditsSummary for /credits,
// toLanguagesData and the captions-off answer for /transcript/languages.
const (
	creditsJSON       = `{"success":true,"data":{"plan_credits_left":5,"topup_credits_left":87,"total_credits_left":92,"plan":"monthly","rate_limit_per_minute":200}}`
	languagesJSON     = `{"success":true,"data":{"video_id":"kJQP7kiw5Fk","default_language_code":"en","languages":[{"language_code":"en","name":"English - en","caption_type":"manual"},{"language_code":"es","name":"Spanish","caption_type":"manual"},{"language_code":"ko","name":"Korean (auto-generated)","caption_type":"auto"}]}}`
	languagesNoneJSON = `{"success":true,"data":{"video_id":"abcdefghijk","default_language_code":null,"languages":[]}}`
)

func TestGetCreditsRequestAndDecoding(t *testing.T) {
	var hits atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != "/credits" {
			t.Errorf("path = %q, want /credits", r.URL.Path)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("query = %q, want none", r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q", got)
		}
		writeJSON(w, 200, creditsJSON)
	})
	got, err := c.GetCredits(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("nil result without an error")
	}
	want := Credits{PlanCreditsLeft: 5, TopupCreditsLeft: 87, TotalCreditsLeft: 92, Plan: "monthly", RateLimitPerMinute: 200}
	if *got != want {
		t.Errorf("credits = %+v, want %+v", *got, want)
	}
	if n := hits.Load(); n != 1 {
		t.Errorf("requests = %d, want 1", n)
	}
}

func TestTranscriptLanguagesRequest(t *testing.T) {
	for _, video := range []string{"kJQP7kiw5Fk", "https://www.youtube.com/watch?v=kJQP7kiw5Fk&t=10s", "https://youtu.be/kJQP7kiw5Fk"} {
		var hits atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			if r.Method != http.MethodGet {
				t.Errorf("method = %q, want GET", r.Method)
			}
			if r.URL.Path != "/transcript/languages" {
				t.Errorf("path = %q, want /transcript/languages", r.URL.Path)
			}
			q := r.URL.Query()
			if len(q) != 1 || len(q["v"]) != 1 || q.Get("v") != video {
				t.Errorf("query = %v, want only v=%q", q, video)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Errorf("Authorization = %q", got)
			}
			writeJSON(w, 200, languagesJSON)
		})
		if _, err := c.TranscriptLanguages(context.Background(), video); err != nil {
			t.Fatalf("%s: unexpected error: %v", video, err)
		}
		if n := hits.Load(); n != 1 {
			t.Errorf("%s: requests = %d, want 1", video, n)
		}
	}
}

func TestTranscriptLanguagesDecoding(t *testing.T) {
	ctx := context.Background()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, languagesJSON) })
	got, err := c.TranscriptLanguages(ctx, "kJQP7kiw5Fk")
	if err != nil || got == nil {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got.VideoID != "kJQP7kiw5Fk" || got.DefaultLanguageCode == nil || *got.DefaultLanguageCode != "en" {
		t.Errorf("bad header fields: %+v", got)
	}
	want := []TranscriptLanguage{
		{LanguageCode: "en", Name: "English - en", CaptionType: "manual"},
		{LanguageCode: "es", Name: "Spanish", CaptionType: "manual"},
		{LanguageCode: "ko", Name: "Korean (auto-generated)", CaptionType: "auto"},
	}
	if len(got.Languages) != len(want) {
		t.Fatalf("languages = %+v", got.Languages)
	}
	for i := range want {
		if got.Languages[i] != want[i] {
			t.Errorf("language %d = %+v, want %+v", i, got.Languages[i], want[i])
		}
	}

	// Captions turned off: a success with a null default and an empty list.
	c = newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, languagesNoneJSON) })
	got, err = c.TranscriptLanguages(ctx, "abcdefghijk")
	if err != nil || got == nil {
		t.Fatalf("captions off: got %+v, %v", got, err)
	}
	if got.VideoID != "abcdefghijk" || got.DefaultLanguageCode != nil || len(got.Languages) != 0 {
		t.Errorf("captions off: %+v", got)
	}

	// Null and an empty string stay different for the caller.
	c = newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"success":true,"data":{"video_id":"abcdefghijk","default_language_code":"","languages":[]}}`)
	})
	got, err = c.TranscriptLanguages(ctx, "abcdefghijk")
	if err != nil || got == nil {
		t.Fatalf("empty string: got %+v, %v", got, err)
	}
	if got.DefaultLanguageCode == nil || *got.DefaultLanguageCode != "" {
		t.Errorf("empty string default was not kept apart from null: %+v", got)
	}
}

// additionCalls are the two new methods, for tests that treat them alike.
var additionCalls = map[string]func(ctx context.Context, c *Client) (bool, error){
	"credits": func(ctx context.Context, c *Client) (bool, error) {
		got, err := c.GetCredits(ctx)
		return got != nil, err
	},
	"languages": func(ctx context.Context, c *Client) (bool, error) {
		got, err := c.TranscriptLanguages(ctx, "kJQP7kiw5Fk")
		return got != nil, err
	},
}

func TestAdditionsErrorStatuses(t *testing.T) {
	// Bodies as the server builds them (apiGateway.ts errorResponse and
	// transcriptService.ts apiErrorToResponse). The live /credits route cannot
	// answer 402 or 404; those rows check the client's mapping only.
	statuses := []struct {
		status int
		code   string
		body   string
		is     func(error) bool
		check  func(t *testing.T, e *APIError)
	}{
		{401, "INVALID_API_KEY", `{"success":false,"code":"INVALID_API_KEY","message":"This API key is invalid or has been revoked.","keysUrl":"https://example.test/developers","docsUrl":"https://example.test/docs"}`, nil, nil},
		{401, "MISSING_API_KEY", `{"success":false,"code":"MISSING_API_KEY","message":"Provide an API key.","keysUrl":"https://example.test/developers","docsUrl":"https://example.test/docs"}`, nil, nil},
		{404, "VIDEO_UNAVAILABLE", `{"success":false,"code":"VIDEO_UNAVAILABLE","message":"This video is unavailable."}`, IsNotFound, nil},
		{402, "PAYMENT_REQUIRED", `{"success":false,"code":"PAYMENT_REQUIRED","message":"You have used all your credits.","creditsLeft":0,"topupCreditsLeft":2,"upgradeUrl":"https://example.test/up"}`, IsPaymentRequired,
			func(t *testing.T, e *APIError) {
				if e.CreditsLeft != 0 || e.TopupCreditsLeft != 2 || e.UpgradeURL != "https://example.test/up" {
					t.Errorf("402 fields: %+v", e)
				}
			}},
		{400, "INVALID_URL", `{"success":false,"code":"INVALID_URL","message":"Not a recognizable YouTube video URL or id."}`, nil, nil},
	}
	helpers := map[string]func(error) bool{"IsNotFound": IsNotFound, "IsPaymentRequired": IsPaymentRequired, "IsRateLimited": IsRateLimited}
	for name, call := range additionCalls {
		for _, s := range statuses {
			t.Run(name+"/"+s.code, func(t *testing.T) {
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.status, s.body) })
				gotResult, err := call(context.Background(), c)
				if gotResult {
					t.Errorf("want a nil result with the error")
				}
				var e *APIError
				if !errors.As(err, &e) {
					t.Fatalf("want *APIError, got %v", err)
				}
				if e.Status != s.status || e.Code != s.code || e.Message == "" {
					t.Errorf("got status=%d code=%q message=%q", e.Status, e.Code, e.Message)
				}
				for helperName, helper := range helpers {
					if got, want := helper(err), helperFor(s.status) == helperName; got != want {
						t.Errorf("%s = %v for status %d", helperName, got, s.status)
					}
				}
				if s.is != nil && !s.is(err) {
					t.Errorf("helper did not match")
				}
				if s.check != nil {
					s.check(t, e)
				}
			})
		}
	}
}

// helperFor names the one IsXxx helper that must match status, if any.
func helperFor(status int) string {
	switch status {
	case 404:
		return "IsNotFound"
	case 402:
		return "IsPaymentRequired"
	case 429:
		return "IsRateLimited"
	}
	return ""
}

// The client does not retry on its own. The new methods must send exactly as
// many requests on 429 and 503 as an existing simple GET method does.
func TestAdditionsRetryCountsMatchVideoDetails(t *testing.T) {
	replies := []struct {
		status     int
		code       string
		body       string
		retryAfter string
	}{
		{429, "RATE_LIMITED", `{"success":false,"code":"RATE_LIMITED","message":"Rate limit exceeded for your plan tier.","requestsThisMinute":61}`, "0"},
		{503, "UPSTREAM_UNAVAILABLE", `{"success":false,"code":"UPSTREAM_UNAVAILABLE","message":"Temporarily unable to fetch this video right now. Please try again shortly."}`, ""},
	}
	for _, reply := range replies {
		count := func(call func(c *Client) error) (int32, error) {
			var hits atomic.Int32
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				if reply.retryAfter != "" {
					w.Header().Set("Retry-After", reply.retryAfter)
				}
				writeJSON(w, reply.status, reply.body)
			})
			err := call(c)
			return hits.Load(), err
		}
		baseline, err := count(func(c *Client) error { _, err := c.VideoDetails(context.Background(), "abc"); return err })
		if baseline < 1 || err == nil {
			t.Fatalf("status %d: baseline made %d requests, err %v", reply.status, baseline, err)
		}
		for name, call := range additionCalls {
			n, err := count(func(c *Client) error { _, err := call(context.Background(), c); return err })
			if n != baseline {
				t.Errorf("status %d: %s made %d requests, VideoDetails made %d", reply.status, name, n, baseline)
			}
			var e *APIError
			if !errors.As(err, &e) || e.Status != reply.status || e.Code != reply.code {
				t.Errorf("status %d: %s returned %v", reply.status, name, err)
			}
			if got, want := IsRateLimited(err), reply.status == 429; got != want {
				t.Errorf("status %d: %s IsRateLimited = %v", reply.status, name, got)
			}
		}
	}
}

func TestTranscriptLanguagesRefusesEmptyVideo(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("no request expected, got %s", r.URL)
	})
	ctx := context.Background()
	_, wantErr := c.VideoDetails(ctx, "")
	if wantErr == nil {
		t.Fatal("VideoDetails accepted an empty video")
	}
	for _, video := range []string{"", " ", "\t\n ", "\u00a0"} {
		got, err := c.TranscriptLanguages(ctx, video)
		if err == nil {
			t.Errorf("%q: want an error", video)
			continue
		}
		if got != nil {
			t.Errorf("%q: want a nil result, got %+v", video, got)
		}
		if err.Error() != wantErr.Error() {
			t.Errorf("%q: error = %q, want %q", video, err, wantErr)
		}
	}
}

// A 2xx answer without data is an error, as for the other simple GET methods.
func TestAdditionsNoDataIsAnError(t *testing.T) {
	for _, body := range []string{`{"success":true}`, `{"success":true,"data":null}`} {
		for name, call := range additionCalls {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, body) })
			got, err := call(context.Background(), c)
			if err == nil || got {
				t.Errorf("%s with %s: got result=%v err=%v", name, body, got, err)
			}
		}
	}
}

func TestAdditionsContextCancelled(t *testing.T) {
	for name, call := range additionCalls {
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, creditsJSON) })
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := call(ctx, c); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: want canceled, got %v", name, err)
		}
	}
}

func TestAdditionsErrorsNeverShowTheKey(t *testing.T) {
	const key = "gyt_live_SECRET_9f8e7d6c5b4a"
	ctx := context.Background()

	var failures []error
	collect := func(label string, c *Client, callCtx context.Context) {
		for name, call := range additionCalls {
			_, err := call(callCtx, c)
			if err == nil {
				t.Errorf("%s/%s: want an error", label, name)
				continue
			}
			failures = append(failures, err)
		}
	}

	replies := []struct {
		status int
		body   string
	}{
		{401, `{"success":false,"code":"INVALID_API_KEY","message":"This API key is invalid or has been revoked."}`},
		{402, `{"success":false,"code":"PAYMENT_REQUIRED","message":"You have used all your credits.","creditsLeft":0,"topupCreditsLeft":0,"upgradeUrl":"https://example.test/up"}`},
		{404, `{"success":false,"code":"VIDEO_UNAVAILABLE","message":"This video is unavailable."}`},
		{429, `{"success":false,"code":"RATE_LIMITED","message":"Rate limit exceeded for your plan tier."}`},
		{503, `{"success":false,"code":"UPSTREAM_UNAVAILABLE","message":"Temporarily unable to fetch this video right now."}`},
		{502, `<html>bad gateway</html>`},
		{200, `not json`},
		{200, `{"success":true,"data":"wrong type"}`},
		{200, `{"success":true,"data":null}`},
	}
	for _, reply := range replies {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("Authorization"); got != "Bearer "+key {
				t.Errorf("Authorization = %q", got)
			}
			writeJSON(w, reply.status, reply.body)
		}))
		collect(http.StatusText(reply.status), New(key, WithBaseURL(srv.URL), WithHTTPClient(srv.Client())), ctx)
		srv.Close()
	}

	// A server that is gone: the transport error carries the URL, not the key.
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	goneClient := New(key, WithBaseURL(gone.URL), WithHTTPClient(gone.Client()))
	gone.Close()
	collect("closed server", goneClient, ctx)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	collect("cancelled", goneClient, cancelled)

	_, err := goneClient.TranscriptLanguages(ctx, " ")
	if err == nil {
		t.Fatal("blank video: want an error")
	}
	failures = append(failures, err)

	if len(failures) != 2*len(replies)+2+2+1 {
		t.Fatalf("collected %d errors", len(failures))
	}
	for _, err := range failures {
		if strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "SECRET") {
			t.Errorf("error text shows the API key: %q", err)
		}
	}
}

func TestUserAgentCarriesTheVersion(t *testing.T) {
	var got string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(creditsJSON))
	})
	if _, err := c.GetCredits(context.Background()); err != nil {
		t.Fatal(err)
	}
	if want := "getyoutubetranscript-go/" + Version; got != want {
		t.Fatalf("User-Agent = %q, want %q", got, want)
	}
	if Version != "0.2.0" {
		t.Fatalf("Version = %q: set it to the tag being released", Version)
	}
}
