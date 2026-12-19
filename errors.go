package getyoutubetranscript

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// APIError is returned for any non-2xx answer from the API.
//
// Use errors.As to read it, or the IsXxx helpers for the common cases.
type APIError struct {
	// Status is the HTTP status code.
	Status int
	// Code is the API's error code, for example "RATE_LIMITED". It can be
	// empty when the answer was not the API's JSON error shape.
	Code string
	// Message is a human-readable description.
	Message string
	// RetryAfter is how long to wait before retrying, from the Retry-After
	// header. It is zero when the header was absent.
	RetryAfter time.Duration
	// CreditsLeft and TopupCreditsLeft are set on 402 answers.
	CreditsLeft      int
	TopupCreditsLeft int
	// UpgradeURL is where to add credits, set on 402 answers.
	UpgradeURL string
	// CreditsRequired is set on a 402 answer to an AI transcript request.
	CreditsRequired int
	// Job is set when a failed AI transcript job is reported.
	Job *Job
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("getyoutubetranscript: %d %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("getyoutubetranscript: %d: %s", e.Status, e.Message)
}

func asAPIError(err error) (*APIError, bool) {
	var e *APIError
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// IsRateLimited reports whether err is a 429 answer. Wait APIError.RetryAfter
// (when set) before retrying.
func IsRateLimited(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.Status == http.StatusTooManyRequests
}

// IsPaymentRequired reports whether err is a 402 answer: the account is out
// of credits.
func IsPaymentRequired(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.Status == http.StatusPaymentRequired
}

// IsNotFound reports whether err is a 404 answer, for example a video with
// no captions or one that is unavailable.
func IsNotFound(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.Status == http.StatusNotFound
}

// JobPendingError is returned by GetTranscript when an AI transcript is still
// being made (mode "auto" or "generate" answered 202). Poll GetTranscriptJob
// or WaitForTranscriptJob with Job.ID.
type JobPendingError struct {
	Job Job
}

// Error implements the error interface.
func (e *JobPendingError) Error() string {
	return "getyoutubetranscript: AI transcript job " + e.Job.ID + " is still " + e.Job.Status
}

func asPending(err error, target **JobPendingError) bool {
	return errors.As(err, target)
}

// JobWaitError is returned when waiting for an AI transcript job ends without
// a transcript. It keeps the job ID so the job can still be read later with
// GetTranscriptJob, and wraps the cause: errors.Is and errors.As reach
// context.DeadlineExceeded, *APIError and so on.
type JobWaitError struct {
	// JobID is the ID of the AI transcript job.
	JobID string
	// Err is why the wait ended.
	Err error
}

// Error implements the error interface.
func (e *JobWaitError) Error() string {
	return "getyoutubetranscript: AI transcript job " + e.JobID + ": " + e.Err.Error()
}

// Unwrap returns the cause.
func (e *JobWaitError) Unwrap() error { return e.Err }

// JobID returns the AI transcript job ID carried by err, if any. It works for
// *JobWaitError and *JobPendingError, including when they are wrapped.
func JobID(err error) (string, bool) {
	var w *JobWaitError
	if errors.As(err, &w) {
		return w.JobID, true
	}
	var p *JobPendingError
	if errors.As(err, &p) {
		return p.Job.ID, true
	}
	return "", false
}
