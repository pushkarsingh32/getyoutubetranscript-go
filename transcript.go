package getyoutubetranscript

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// LangOriginal asks for the language spoken in the video, not a dub or a
// translation. Use it as TranscriptOptions.Lang or BatchOptions.Language.
const LangOriginal = "original"

// Transcript modes for TranscriptOptions.Mode.
const (
	// ModeNative returns captions only. It is the default.
	ModeNative = "native"
	// ModeAuto returns captions when the video has them and otherwise makes an
	// AI transcript from the audio. The AI path can answer with a
	// *JobPendingError.
	ModeAuto = "auto"
	// ModeGenerate always makes an AI transcript.
	ModeGenerate = "generate"
)

// TranscriptOptions are the optional parameters of GetTranscript. A nil
// *TranscriptOptions uses the defaults.
type TranscriptOptions struct {
	// Lang is a caption language code such as "en" or "es", or LangOriginal.
	// Empty uses the API default, English.
	Lang string
	// Timestamps adds per-line Segments to the result.
	Timestamps bool
	// Translate is a language code to machine-translate into, such as "es".
	// It cannot be combined with ModeAuto or ModeGenerate.
	Translate string
	// Mode is ModeNative, ModeAuto or ModeGenerate. Empty means ModeNative.
	Mode string
}

func (o *TranscriptOptions) values(video string) url.Values {
	q := url.Values{"v": {video}}
	if o == nil {
		return q
	}
	if o.Lang != "" {
		q.Set("language", o.Lang)
	}
	if o.Timestamps {
		q.Set("timestamps", "true")
	}
	if o.Translate != "" {
		q.Set("translate", o.Translate)
	}
	if o.Mode != "" {
		q.Set("mode", o.Mode)
	}
	return q
}

// GetTranscript fetches the transcript of a video. video is a YouTube URL or
// an 11-character video ID.
//
// With Mode set to ModeAuto or ModeGenerate the API may answer 202 while an AI
// transcript is being made. GetTranscript then returns a *JobPendingError;
// use GetTranscriptWait to poll for the result instead.
func (c *Client) GetTranscript(ctx context.Context, video string, opts *TranscriptOptions) (*Transcript, error) {
	if video == "" {
		return nil, errMissing("video")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/transcript?"+opts.values(video).Encode(), nil)
	if err != nil {
		return nil, err
	}
	var t Transcript
	env, err := c.doEnvelope(req, &t)
	if err != nil {
		return nil, err
	}
	if err := jobOutcome(env); err != nil {
		return nil, err
	}
	return &t, nil
}

// jobOutcome turns an answer without a transcript into an error: a pending
// job, a job that ended without a transcript, or a malformed answer. It
// returns nil when the answer carries data.
func jobOutcome(env *envelope) error {
	if !noData(env) {
		return nil
	}
	j := env.Job
	if j == nil {
		return errNoData
	}
	switch j.Status {
	case "done":
		return &JobWaitError{JobID: j.ID, Err: errors.New("job is done but the answer had no transcript")}
	case "failed":
		e := &APIError{Status: http.StatusAccepted, Message: "AI transcript job failed", Job: j}
		if j.Error != nil {
			e.Code, e.Message = j.Error.Code, j.Error.Message
		}
		return &JobWaitError{JobID: j.ID, Err: e}
	default:
		return &JobPendingError{Job: *j}
	}
}

// noData reports whether the answer carried no transcript (a 202 job answer).
func noData(env *envelope) bool {
	return len(env.Data) == 0 || string(env.Data) == "null"
}

// GetTranscriptJob checks an AI transcript job. It returns the transcript
// when the job is done and a *JobPendingError while it is queued or running.
// A failed job returns an *APIError.
func (c *Client) GetTranscriptJob(ctx context.Context, jobID string, timestamps bool) (*Transcript, error) {
	if jobID == "" {
		return nil, errMissing("jobID")
	}
	q := url.Values{"id": {jobID}}
	if timestamps {
		q.Set("timestamps", "true")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/transcript/jobs?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	var t Transcript
	env, err := c.doEnvelope(req, &t)
	if err != nil {
		return nil, err
	}
	if err := jobOutcome(env); err != nil {
		return nil, err
	}
	return &t, nil
}

// WaitForTranscriptJob polls GetTranscriptJob until the job finishes or the
// context ends. interval is the wait between polls; zero uses 5 seconds, the
// API's suggested interval. Temporary poll errors (429, 502, 503, 504) are
// retried until the context ends. A failed job is final: the API answers it
// with an error status such as 502 AI_FAILED and the job in the body, and the
// wait returns at once.
//
// Any error is returned as a *JobWaitError that carries the job ID and wraps
// the cause, so the job can still be read later with GetTranscriptJob.
func (c *Client) WaitForTranscriptJob(ctx context.Context, jobID string, timestamps bool, interval time.Duration) (*Transcript, error) {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	for {
		t, err := c.GetTranscriptJob(ctx, jobID, timestamps)
		if err == nil {
			return t, nil
		}
		wait := interval
		var pending *JobPendingError
		var apiErr *APIError
		switch {
		case asPending(err, &pending):
		case errors.As(err, &apiErr) && isTransient(apiErr.Status) && !isFailedJob(apiErr):
			if apiErr.RetryAfter > 0 {
				wait = apiErr.RetryAfter
			}
		default:
			return nil, wrapWait(jobID, err)
		}
		if err := sleep(ctx, wait); err != nil {
			return nil, wrapWait(jobID, err)
		}
	}
}

func isTransient(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// isFailedJob reports whether an error answer is the job's final failure
// rather than a temporary problem. The API answers a failed job with its
// error status (502 AI_FAILED, for example) and the job in the body.
func isFailedJob(e *APIError) bool {
	return e.Code == "AI_FAILED" || (e.Job != nil && e.Job.Status == "failed")
}

func wrapWait(jobID string, err error) error {
	var w *JobWaitError
	if errors.As(err, &w) {
		return err
	}
	return &JobWaitError{JobID: jobID, Err: err}
}

// sleep waits d or until ctx ends.
func sleep(ctx context.Context, d time.Duration) error {
	tm := time.NewTimer(d)
	defer tm.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-tm.C:
		return nil
	}
}

// GetTranscriptWait is GetTranscript that also waits for an AI transcript job
// to finish, with the behaviour of WaitForTranscriptJob. interval is the wait
// between polls; zero uses 5 seconds.
func (c *Client) GetTranscriptWait(ctx context.Context, video string, opts *TranscriptOptions, interval time.Duration) (*Transcript, error) {
	t, err := c.GetTranscript(ctx, video, opts)
	var pending *JobPendingError
	if !asPending(err, &pending) {
		return t, err
	}
	ts := opts != nil && opts.Timestamps
	return c.WaitForTranscriptJob(ctx, pending.Job.ID, ts, interval)
}
