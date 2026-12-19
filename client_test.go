package getyoutubetranscript

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// newTestClient starts a server running h and returns a Client pointed at it.
func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New("test-key", WithBaseURL(srv.URL+"/"), WithHTTPClient(srv.Client()))
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

const jobJSON = `{"job_id":"j1","status":"running","video_id":"abcdefghijk","credits_charged":3,"poll_url":"/x","poll_interval_seconds":5,"created_at":"t"}`

func TestMethodsSuccess(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		wantPath string
		wantQ    map[string]string
		wantBody string
		reply    string
		status   int
		call     func(c *Client) (any, error)
		check    func(t *testing.T, got any)
	}{
		{
			name: "transcript", wantPath: "/transcript", status: 200,
			wantQ: map[string]string{"v": "dQw4w9WgXcQ", "language": "es", "timestamps": "true", "translate": "de", "mode": "native"},
			reply: `{"success":true,"data":{"video_id":"dQw4w9WgXcQ","title":"T","transcript":"hi","word_count":1,"caption_type":"manual","segments":[{"start":1.5,"duration":2,"text":"hi"}]}}`,
			call: func(c *Client) (any, error) {
				return c.GetTranscript(ctx, "dQw4w9WgXcQ", &TranscriptOptions{Lang: "es", Timestamps: true, Translate: "de", Mode: ModeNative})
			},
			check: func(t *testing.T, got any) {
				tr := got.(*Transcript)
				if tr.Text != "hi" || len(tr.Segments) != 1 || tr.Segments[0].Start != 1.5 {
					t.Errorf("bad transcript: %+v", tr)
				}
			},
		},
		{
			name: "search", wantPath: "/search", status: 200,
			wantQ: map[string]string{"q": "lofi", "type": "channel", "limit": "5"},
			reply: `{"success":true,"data":{"query":"lofi","channel_results":[{"title":"A","channelId":"UC1"}],"continuation_token":"tok"}}`,
			call:  func(c *Client) (any, error) { return c.Search(ctx, "lofi", &SearchOptions{Type: "channel", Limit: 5}) },
			check: func(t *testing.T, got any) {
				r := got.(*SearchResults)
				if len(r.ChannelResults) != 1 || r.ContinuationToken != "tok" {
					t.Errorf("bad results: %+v", r)
				}
			},
		},
		{
			name: "playlist", wantPath: "/playlist", status: 200,
			wantQ: map[string]string{"list": "PL1"},
			reply: `{"success":true,"data":{"playlist_id":"PL1","videos":[{"id":"v1","title":"One","position":1}],"has_more":true,"continuation_token":"c"}}`,
			call:  func(c *Client) (any, error) { return c.PlaylistVideos(ctx, "PL1", "") },
			check: func(t *testing.T, got any) {
				p := got.(*PlaylistPage)
				if p.Videos[0].ID != "v1" || !p.HasMore {
					t.Errorf("bad page: %+v", p)
				}
			},
		},
		{
			name: "channel videos", wantPath: "/channel/videos", status: 200,
			wantQ: map[string]string{"channel": "@x", "tab": "shorts", "sort": "popular"},
			reply: `{"success":true,"data":{"videos":[{"id":"v1","title":"One"}],"has_more":false,"continuation_token":null}}`,
			call: func(c *Client) (any, error) {
				return c.ChannelVideos(ctx, "@x", &ChannelVideosOptions{Tab: "shorts", Sort: "popular"})
			},
			check: func(t *testing.T, got any) {
				if p := got.(*ChannelVideosPage); len(p.Videos) != 1 || p.ContinuationToken != "" {
					t.Errorf("bad page: %+v", p)
				}
			},
		},
		{
			name: "video details", wantPath: "/video", status: 200,
			wantQ: map[string]string{"v": "abc"},
			reply: `{"success":true,"data":{"video_id":"abc","title":"T","views":"12","duration":213,"channel":{"name":"N"},"keywords":["a"]}}`,
			call:  func(c *Client) (any, error) { return c.VideoDetails(ctx, "abc") },
			check: func(t *testing.T, got any) {
				if v := got.(*VideoDetails); v.Views != "12" || v.Channel.Name != "N" || v.Duration != 213 {
					t.Errorf("bad details: %+v", v)
				}
			},
		},
		{
			name: "comments", wantPath: "/video/comments", status: 200,
			wantQ: map[string]string{"v": "abc", "continuation": "c1"},
			reply: `{"success":true,"data":{"video_id":"abc","comments":[{"comment_id":"k","text":"nice","replies":3,"channel":{"handle":"@h"}}],"has_more":false}}`,
			call:  func(c *Client) (any, error) { return c.Comments(ctx, "abc", "c1") },
			check: func(t *testing.T, got any) {
				if p := got.(*CommentsPage); p.Comments[0].Replies != 3 || p.Comments[0].Channel.Handle != "@h" {
					t.Errorf("bad comments: %+v", p)
				}
			},
		},
		{
			name: "batch create", wantPath: "/batch", status: 202,
			wantBody: `{"videos":["a","b"],"language":"en","timestamps":true}`,
			reply:    `{"success":true,"data":{"batch_id":"b1","status":"queued","total":2,"pending":2,"webhook_secret":"whsec_x"}}`,
			call: func(c *Client) (any, error) {
				return c.CreateBatch(ctx, []string{"a", "b"}, &BatchOptions{Language: "en", Timestamps: true, IdempotencyKey: "k1"})
			},
			check: func(t *testing.T, got any) {
				if b := got.(*Batch); b.ID != "b1" || b.WebhookSecret != "whsec_x" || b.Pending != 2 {
					t.Errorf("bad batch: %+v", b)
				}
			},
		},
		{
			name: "batch get", wantPath: "/batch", status: 200,
			wantQ: map[string]string{"id": "b1", "offset": "20", "limit": "10"},
			reply: `{"success":true,"data":{"batch_id":"b1","status":"completed","total":2,"items":[{"position":0,"video_id":"v1","status":"succeeded","charged":true,"title":"T","transcript":"hello"},{"position":1,"video_id":"v2","status":"failed","error_code":"VIDEO_UNAVAILABLE"}],"next_offset":null}}`,
			call:  func(c *Client) (any, error) { return c.GetBatch(ctx, "b1", 20, 10) },
			check: func(t *testing.T, got any) {
				b := got.(*Batch)
				if b.Items[0].Transcript == nil || b.Items[0].Transcript.Text != "hello" || b.Items[0].Transcript.VideoID != "v1" || b.Items[0].VideoID != "v1" || b.Items[1].Transcript != nil || b.Items[1].ErrorCode != "VIDEO_UNAVAILABLE" || b.NextOffset != nil {
					t.Errorf("bad batch: %+v", b)
				}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.wantPath {
					t.Errorf("path = %q, want %q", r.URL.Path, tc.wantPath)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
					t.Errorf("Authorization = %q", got)
				}
				for k, v := range tc.wantQ {
					if got := r.URL.Query().Get(k); got != v {
						t.Errorf("query %s = %q, want %q", k, got, v)
					}
				}
				if tc.wantBody != "" {
					var got, want map[string]any
					_ = json.NewDecoder(r.Body).Decode(&got)
					_ = json.Unmarshal([]byte(tc.wantBody), &want)
					if g, _ := json.Marshal(got); string(g) != mustMarshal(want) {
						t.Errorf("body = %s, want %s", g, tc.wantBody)
					}
					if r.Header.Get("Idempotency-Key") != "k1" {
						t.Errorf("missing Idempotency-Key")
					}
				}
				writeJSON(w, tc.status, tc.reply)
			})
			got, err := tc.call(c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tc.check(t, got)
		})
	}
}

func mustMarshal(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestErrorStatuses(t *testing.T) {
	calls := map[string]func(c *Client) error{
		"transcript": func(c *Client) error { _, err := c.GetTranscript(context.Background(), "abc", nil); return err },
		"search":     func(c *Client) error { _, err := c.Search(context.Background(), "q", nil); return err },
		"playlist":   func(c *Client) error { _, err := c.PlaylistVideos(context.Background(), "PL", ""); return err },
		"channel":    func(c *Client) error { _, err := c.ChannelVideos(context.Background(), "@c", nil); return err },
		"video":      func(c *Client) error { _, err := c.VideoDetails(context.Background(), "abc"); return err },
		"comments":   func(c *Client) error { _, err := c.Comments(context.Background(), "abc", ""); return err },
		"batch":      func(c *Client) error { _, err := c.CreateBatch(context.Background(), []string{"a"}, nil); return err },
		"get batch":  func(c *Client) error { _, err := c.GetBatch(context.Background(), "b", 0, 0); return err },
	}
	statuses := []struct {
		status     int
		code       string
		body       string
		retryAfter string
		is         func(error) bool
		check      func(t *testing.T, e *APIError)
	}{
		{404, "TRANSCRIPT_NOT_FOUND", `{"success":false,"code":"TRANSCRIPT_NOT_FOUND","message":"No captions."}`, "", IsNotFound, nil},
		{402, "PAYMENT_REQUIRED", `{"success":false,"code":"PAYMENT_REQUIRED","message":"Out.","creditsLeft":0,"topupCreditsLeft":2,"upgradeUrl":"https://example.test/up"}`, "", IsPaymentRequired,
			func(t *testing.T, e *APIError) {
				if e.TopupCreditsLeft != 2 || e.UpgradeURL != "https://example.test/up" {
					t.Errorf("402 fields: %+v", e)
				}
			}},
		{429, "RATE_LIMITED", `{"success":false,"code":"RATE_LIMITED","message":"Slow down."}`, "7", IsRateLimited,
			func(t *testing.T, e *APIError) {
				if e.RetryAfter != 7*time.Second {
					t.Errorf("RetryAfter = %v", e.RetryAfter)
				}
			}},
		{401, "INVALID_API_KEY", `{"success":false,"code":"INVALID_API_KEY","message":"bad key"}`, "", nil, nil},
		{502, "", `<html>bad gateway</html>`, "", nil, func(t *testing.T, e *APIError) {
			if e.Message != "Bad Gateway" {
				t.Errorf("fallback message = %q", e.Message)
			}
		}},
	}
	for name, call := range calls {
		for _, s := range statuses {
			t.Run(name+"/"+http.StatusText(s.status), func(t *testing.T) {
				c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if s.retryAfter != "" {
						w.Header().Set("Retry-After", s.retryAfter)
					}
					writeJSON(w, s.status, s.body)
				})
				err := call(c)
				var e *APIError
				if !errors.As(err, &e) {
					t.Fatalf("want *APIError, got %v", err)
				}
				if e.Status != s.status || e.Code != s.code {
					t.Errorf("got status=%d code=%q", e.Status, e.Code)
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

func TestValidationBeforeRequest(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("no request expected, got %s", r.URL)
	})
	ctx := context.Background()
	over := make([]string, MaxBatchVideos+1)
	checks := []error{
		first(c.GetTranscript(ctx, "", nil)),
		first(c.Search(ctx, "", nil)),
		first(c.PlaylistVideos(ctx, "", "")),
		first(c.ChannelVideos(ctx, "", nil)),
		first(c.VideoDetails(ctx, "")),
		first(c.Comments(ctx, "", "")),
		first(c.CreateBatch(ctx, nil, nil)),
		first(c.CreateBatch(ctx, over, nil)),
		first(c.GetBatch(ctx, "", 0, 0)),
		first(c.GetTranscriptJob(ctx, "", false)),
	}
	for i, err := range checks {
		if err == nil {
			t.Errorf("case %d: want error", i)
		}
	}
}

func first[T any](_ T, err error) error { return err }

func TestAutoModePendingAndWait(t *testing.T) {
	polls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/transcript":
			if r.URL.Query().Get("mode") != "auto" {
				t.Errorf("mode = %q", r.URL.Query().Get("mode"))
			}
			writeJSON(w, 202, `{"success":true,"data":null,"job":`+jobJSON+`}`)
		case "/transcript/jobs":
			if r.URL.Query().Get("id") != "j1" || r.URL.Query().Get("timestamps") != "true" {
				t.Errorf("bad poll query %v", r.URL.Query())
			}
			polls++
			if polls < 2 {
				writeJSON(w, 202, `{"success":true,"data":null,"job":`+jobJSON+`}`)
				return
			}
			writeJSON(w, 200, `{"success":true,"data":{"video_id":"abcdefghijk","transcript":"done","caption_type":"ai","source":"ai"},"job":{"job_id":"j1","status":"done"}}`)
		}
	})
	ctx := context.Background()

	_, err := c.GetTranscript(ctx, "abcdefghijk", &TranscriptOptions{Mode: ModeAuto, Timestamps: true})
	var pending *JobPendingError
	if !errors.As(err, &pending) || pending.Job.ID != "j1" {
		t.Fatalf("want JobPendingError, got %v", err)
	}

	got, err := c.GetTranscriptWait(ctx, "abcdefghijk", &TranscriptOptions{Mode: ModeAuto, Timestamps: true}, time.Millisecond)
	if err != nil || got.Text != "done" || got.Source != "ai" {
		t.Fatalf("wait: %+v, %v", got, err)
	}
}

func TestWaitStopsOnFailedJobAndContext(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 422, `{"success":false,"code":"AI_FAILED","message":"failed"}`)
	})
	_, err := c.WaitForTranscriptJob(context.Background(), "j1", false, time.Millisecond)
	var e *APIError
	if !errors.As(err, &e) || e.Code != "AI_FAILED" {
		t.Fatalf("want AI_FAILED, got %v", err)
	}

	c = newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 202, `{"success":true,"data":null,"job":`+jobJSON+`}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := c.WaitForTranscriptJob(ctx, "j1", false, time.Hour); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}
}

func TestContextCancelled(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, `{}`) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.VideoDetails(ctx, "abc"); !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}
