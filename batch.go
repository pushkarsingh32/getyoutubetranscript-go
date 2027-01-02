package getyoutubetranscript

import (
	"context"
	"errors"
	"net/url"
	"strconv"
)

// MaxBatchVideos is the most videos one batch can hold.
const MaxBatchVideos = 100

// BatchOptions are the optional parameters of CreateBatch.
type BatchOptions struct {
	// Language is the caption language code, or LangOriginal for the language
	// spoken in each video. Empty uses the API default, English.
	Language string `json:"language,omitempty"`
	// Timestamps adds per-line segments to each result.
	Timestamps bool `json:"timestamps,omitempty"`
	// WebhookURL is a public https URL notified when the batch finishes.
	WebhookURL string `json:"webhook_url,omitempty"`
	// IdempotencyKey makes retries safe: the same key returns the original
	// batch instead of creating a new one.
	IdempotencyKey string `json:"-"`
}

// CreateBatch queues transcripts for up to MaxBatchVideos videos. Each entry
// is a URL or video ID. It returns at once; poll GetBatch for the results.
func (c *Client) CreateBatch(ctx context.Context, videos []string, opts *BatchOptions) (*Batch, error) {
	if len(videos) == 0 {
		return nil, errMissing("videos")
	}
	if len(videos) > MaxBatchVideos {
		return nil, errors.New("getyoutubetranscript: a batch holds at most " + strconv.Itoa(MaxBatchVideos) + " videos")
	}
	body := struct {
		Videos []string `json:"videos"`
		BatchOptions
	}{Videos: videos}
	var headers map[string]string
	if opts != nil {
		body.BatchOptions = *opts
		if opts.IdempotencyKey != "" {
			headers = map[string]string{"Idempotency-Key": opts.IdempotencyKey}
		}
	}
	var out Batch
	if err := c.postJSON(ctx, "/batch", body, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetBatch returns a batch's status and a page of its items. offset is the
// index of the first item; limit is the page size (the API allows 1 to 50,
// zero means the API default). Continue with Batch.NextOffset.
func (c *Client) GetBatch(ctx context.Context, batchID string, offset, limit int) (*Batch, error) {
	if batchID == "" {
		return nil, errMissing("batchID")
	}
	q := url.Values{"id": {batchID}}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out Batch
	if err := c.get(ctx, "/batch", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
