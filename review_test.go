package getyoutubetranscript

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// Defect 1: the job ID survives an early end of the wait.
func TestWaitKeepsJobIDOnContextExpiry(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 202, `{"success":true,"data":null,"job":`+jobJSON+`}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := c.WaitForTranscriptJob(ctx, "j1", false, time.Hour)
	if id, ok := JobID(err); !ok || id != "j1" {
		t.Fatalf("JobID = %q, %v (err %v)", id, ok, err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cause not reachable: %v", err)
	}
}

func TestGetTranscriptWaitKeepsJobIDOnContextExpiry(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 202, `{"success":true,"data":null,"job":`+jobJSON+`}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := c.GetTranscriptWait(ctx, "abcdefghijk", &TranscriptOptions{Mode: ModeAuto}, time.Hour)
	if id, ok := JobID(err); !ok || id != "j1" || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}

func TestWaitRetriesTransientPollErrors(t *testing.T) {
	for _, status := range []int{429, 502, 503, 504} {
		var n atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if n.Add(1) < 3 {
				w.Header().Set("Retry-After", "0")
				writeJSON(w, status, `{"success":false,"code":"X","message":"later"}`)
				return
			}
			writeJSON(w, 200, `{"success":true,"data":{"video_id":"v","transcript":"ok"},"job":{"job_id":"j1","status":"done"}}`)
		})
		got, err := c.WaitForTranscriptJob(context.Background(), "j1", false, time.Millisecond)
		if err != nil || got.Text != "ok" {
			t.Fatalf("status %d: %+v, %v", status, got, err)
		}
	}
}

func TestWaitFatalPollErrorCarriesJobIDAndAPIError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 401, `{"success":false,"code":"INVALID_API_KEY","message":"bad"}`)
	})
	_, err := c.WaitForTranscriptJob(context.Background(), "j9", false, time.Millisecond)
	var api *APIError
	if id, ok := JobID(err); !ok || id != "j9" || !errors.As(err, &api) || api.Status != 401 {
		t.Fatalf("got %v", err)
	}
}

// Defect 2: a terminal 202 must not spin.
func TestDoneStatusWithoutDataStops(t *testing.T) {
	for _, status := range []string{"done", "failed"} {
		var n atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			n.Add(1)
			writeJSON(w, 202, `{"success":true,"data":null,"job":{"job_id":"j1","status":"`+status+`","error":{"code":"AI_FAILED","message":"no"}}}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err := c.WaitForTranscriptJob(ctx, "j1", false, time.Millisecond)
		cancel()
		if id, ok := JobID(err); !ok || id != "j1" || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("%s: got %v", status, err)
		}
		if n.Load() != 1 {
			t.Fatalf("%s: polled %d times", status, n.Load())
		}
	}
}

// Defect 3: Retry-After parsing.
func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"7", 7 * time.Second},
		{"0", 0},
		{"", 0},
		{"-5", 0},
		{"abc", 0},
		{"1.5", 0},
		{"99999999999999999999", maxRetryAfter},
		{"9223372036854775807", maxRetryAfter},
		{"999999999", maxRetryAfter},
		{now.Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second},
		{now.Add(-time.Hour).Format(http.TimeFormat), 0},
		{now.Add(1000 * time.Hour).Format(http.TimeFormat), maxRetryAfter},
	}
	for _, tc := range tests {
		if got := parseRetryAfter(tc.in, now); got != tc.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// Defect 4 is covered by the "batch get" case in TestMethodsSuccess
// (Transcript.VideoID) and this test for non-succeeded items.
func TestBatchItemPendingHasNoTranscript(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"success":true,"data":{"batch_id":"b","items":[{"position":0,"video_id":"v","status":"pending","charged":false}]}}`)
	})
	b, err := c.GetBatch(context.Background(), "b", 0, 0)
	if err != nil || b.Items[0].Transcript != nil || b.Items[0].VideoID != "v" {
		t.Fatalf("%+v, %v", b, err)
	}
}

// Defect 6.
func TestCreditsRequiredKept(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 402, `{"success":false,"code":"PAYMENT_REQUIRED","message":"m","credits_required":9}`)
	})
	_, err := c.GetTranscript(context.Background(), "abc", &TranscriptOptions{Mode: ModeGenerate})
	var api *APIError
	if !errors.As(err, &api) || api.CreditsRequired != 9 {
		t.Fatalf("got %v", err)
	}
}

func TestNullDataOnPlainEndpointIsError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"success":true,"data":null}`)
	})
	ctx := context.Background()
	if _, err := c.VideoDetails(ctx, "abc"); err == nil {
		t.Error("VideoDetails: want error")
	}
	if _, err := c.GetTranscript(ctx, "abc", nil); err == nil {
		t.Error("GetTranscript: want error")
	}
}

func TestResponseTooLarge(t *testing.T) {
	old := maxResponseBytes
	maxResponseBytes = 50
	defer func() { maxResponseBytes = old }()
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, `{"success":true,"data":{"video_id":"abc","title":"`+string(make([]byte, 0))+`xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"}}`)
	})
	_, err := c.VideoDetails(context.Background(), "abc")
	if err == nil || !contains(err.Error(), "response too large") {
		t.Fatalf("got %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// A failed job is answered with its error status (502 AI_FAILED, or 503 for a
// job that failed upstream) and the job in the body. That is final: the wait
// must stop at once instead of polling until the context ends.
func TestWaitStopsOnFailedJobAnsweredAs5xx(t *testing.T) {
	cases := []struct {
		status int
		code   string
	}{{502, "AI_FAILED"}, {503, "UPSTREAM_UNAVAILABLE"}}
	for _, tc := range cases {
		var n atomic.Int32
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			n.Add(1)
			writeJSON(w, tc.status, `{"success":false,"code":"`+tc.code+`","message":"The transcript could not be generated. You were not charged.","job":{"job_id":"j1","status":"failed","video_id":"v","credits_charged":0,"poll_interval_seconds":5,"error":{"code":"`+tc.code+`","message":"no"}}}`)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		_, err := c.WaitForTranscriptJob(ctx, "j1", false, time.Millisecond)
		cancel()
		var api *APIError
		if id, ok := JobID(err); !ok || id != "j1" || !errors.As(err, &api) || api.Code != tc.code || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("status %d: got %v", tc.status, err)
		}
		if got := n.Load(); got != 1 {
			t.Fatalf("status %d: %d requests, want 1", tc.status, got)
		}
	}
}

// AI_FAILED without a job in the body is final too.
func TestWaitStopsOnAIFailedWithoutJob(t *testing.T) {
	var n atomic.Int32
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		writeJSON(w, 502, `{"success":false,"code":"AI_FAILED","message":"no"}`)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err := c.WaitForTranscriptJob(ctx, "j1", false, time.Millisecond)
	if errors.Is(err, context.DeadlineExceeded) || n.Load() != 1 {
		t.Fatalf("got %v after %d requests", err, n.Load())
	}
}
