package getyoutubetranscript

import "encoding/json"

// Segment is one caption line. Times are in seconds.
type Segment struct {
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
	Text     string  `json:"text"`
}

// Transcript is a video transcript with metadata.
type Transcript struct {
	VideoID string `json:"video_id"`
	// LanguageCode is the caption track actually returned. It can differ from
	// RequestedLanguage.
	LanguageCode      string `json:"language_code"`
	RequestedLanguage string `json:"requested_language"`
	// OriginalLanguage is the language spoken in the video. Another code than
	// LanguageCode means the text is a dub or a translation. It is empty when
	// YouTube does not say, or when the choice of captions did not depend on it.
	OriginalLanguage string `json:"original_language,omitempty"`
	// AutomaticCaptionLanguages is set only when the text is automatic captions
	// and the video has them in several languages: it is then probably dubbed.
	AutomaticCaptionLanguages []string `json:"automatic_caption_languages,omitempty"`
	// TranslatedTo is set only when a translation was requested.
	TranslatedTo string `json:"translated_to,omitempty"`
	// CaptionType is "manual", "auto" or "ai". It is empty when unknown.
	CaptionType  string `json:"caption_type"`
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	// Text is the whole transcript as one block.
	Text      string `json:"transcript"`
	WordCount int    `json:"word_count"`
	Cached    bool   `json:"cached"`
	// FetchedAt is an RFC 3339 time string. It can be empty.
	FetchedAt string `json:"fetched_at"`
	// Segments is set only when timestamps were requested.
	Segments []Segment `json:"segments,omitempty"`
	// Source is "ai" for AI transcripts and empty otherwise.
	Source          string `json:"source,omitempty"`
	DurationSeconds int    `json:"duration_seconds,omitempty"`
}

// Job is an AI transcript job.
type Job struct {
	ID string `json:"job_id"`
	// Status is "queued", "running", "done" or "failed".
	Status              string    `json:"status"`
	VideoID             string    `json:"video_id"`
	CreditsCharged      int       `json:"credits_charged"`
	PollURL             string    `json:"poll_url"`
	PollIntervalSeconds int       `json:"poll_interval_seconds"`
	CreatedAt           string    `json:"created_at"`
	Error               *JobError `json:"error,omitempty"`
}

// JobError describes why a job failed.
type JobError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ChannelRef is a short channel reference inside a video or search result.
type ChannelRef struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Link      string `json:"link,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
	Verified  bool   `json:"verified,omitempty"`
}

// SearchVideo is one video result from Search.
type SearchVideo struct {
	Title         string     `json:"title"`
	Link          string     `json:"link"`
	VideoID       string     `json:"videoId"`
	Channel       ChannelRef `json:"channel"`
	PublishedDate string     `json:"published_date"`
	Views         string     `json:"views"`
	Length        string     `json:"length"`
	Description   string     `json:"description"`
	Position      int        `json:"position"`
}

// SearchChannel is one channel result from Search with type "channel".
type SearchChannel struct {
	Title       string `json:"title"`
	ChannelID   string `json:"channelId"`
	Link        string `json:"link"`
	Thumbnail   string `json:"thumbnail"`
	Subscribers string `json:"subscribers"`
	Handle      string `json:"handle"`
	Description string `json:"description"`
	Verified    bool   `json:"verified"`
}

// SearchResults is one page of search results. Video searches fill
// VideoResults, channel searches fill ChannelResults.
type SearchResults struct {
	Query          string          `json:"query"`
	VideoResults   []SearchVideo   `json:"video_results"`
	ChannelResults []SearchChannel `json:"channel_results"`
	TotalResults   int             `json:"totalResults"`
	// ContinuationToken is empty on the last page.
	ContinuationToken string `json:"continuation_token"`
}

// ListedVideo is one video in a playlist or channel listing.
type ListedVideo struct {
	Position      int        `json:"position"`
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Link          string     `json:"link"`
	Channel       ChannelRef `json:"channel"`
	Views         string     `json:"views"`
	PublishedTime string     `json:"published_time"`
	Length        string     `json:"length"`
	Thumbnail     string     `json:"thumbnail"`
}

// PlaylistPage is one page of a playlist.
type PlaylistPage struct {
	PlaylistID        string        `json:"playlist_id"`
	Title             string        `json:"title"`
	Videos            []ListedVideo `json:"videos"`
	HasMore           bool          `json:"has_more"`
	ContinuationToken string        `json:"continuation_token"`
}

// ChannelVideosPage is one page of a channel's videos.
type ChannelVideosPage struct {
	Videos            []ListedVideo `json:"videos"`
	HasMore           bool          `json:"has_more"`
	ContinuationToken string        `json:"continuation_token"`
}

// Thumbnail is one thumbnail size.
type Thumbnail struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// VideoDetails is the metadata of one video.
type VideoDetails struct {
	VideoID     string `json:"video_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Channel     struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Subscribers string `json:"subscribers"`
		Thumbnail   string `json:"thumbnail"`
	} `json:"channel"`
	// Views is an exact count as a digit string. Likes is a rounded label.
	Views             string      `json:"views"`
	Likes             string      `json:"likes"`
	UploadDate        string      `json:"upload_date"`
	Duration          int         `json:"duration"`
	DurationFormatted string      `json:"duration_formatted"`
	Thumbnails        []Thumbnail `json:"thumbnails"`
	IsLive            bool        `json:"is_live"`
	IsPrivate         bool        `json:"is_private"`
	Keywords          []string    `json:"keywords"`
}

// Comment is one top-level comment.
type Comment struct {
	CommentID string `json:"comment_id"`
	Link      string `json:"link"`
	Channel   struct {
		ID        string `json:"id"`
		Handle    string `json:"handle"`
		Link      string `json:"link"`
		Thumbnail string `json:"thumbnail"`
	} `json:"channel"`
	PublishedDate string `json:"published_date"`
	Text          string `json:"text"`
	Likes         string `json:"likes"`
	Replies       int    `json:"replies"`
}

// CommentsPage is one page of comments.
type CommentsPage struct {
	VideoID           string    `json:"video_id"`
	Comments          []Comment `json:"comments"`
	HasMore           bool      `json:"has_more"`
	ContinuationToken string    `json:"continuation_token"`
}

// Credits is the credit balance and plan of the account behind the API key.
type Credits struct {
	// PlanCreditsLeft is what is left of this billing period's plan allowance.
	PlanCreditsLeft int `json:"plan_credits_left"`
	// TopupCreditsLeft is what is left of purchased top-ups. They are spent
	// only after the plan allowance is used up.
	TopupCreditsLeft int `json:"topup_credits_left"`
	// TotalCreditsLeft is PlanCreditsLeft plus TopupCreditsLeft: what the key
	// can still spend. Check this one to see whether the key is out of credits.
	TotalCreditsLeft int `json:"total_credits_left"`
	// Plan is the plan the account is on, "free" when it has none.
	Plan string `json:"plan"`
	// RateLimitPerMinute is how many requests the key may make per minute.
	RateLimitPerMinute int `json:"rate_limit_per_minute"`
}

// TranscriptLanguage is one caption language a video offers.
type TranscriptLanguage struct {
	// LanguageCode is the code to pass as TranscriptOptions.Lang.
	LanguageCode string `json:"language_code"`
	// Name is a display name for the track, for example "English" or
	// "Korean (auto-generated)".
	Name string `json:"name"`
	// CaptionType is "manual" for captions the creator uploaded and "auto"
	// for YouTube's automatic captions.
	CaptionType string `json:"caption_type"`
}

// TranscriptLanguages is the list of caption languages of one video.
type TranscriptLanguages struct {
	VideoID string `json:"video_id"`
	// DefaultLanguageCode is the language GetTranscript returns when no Lang
	// is given. It is nil when the video has captions turned off.
	DefaultLanguageCode *string `json:"default_language_code"`
	// Languages has one entry per language and caption type. It is empty
	// when the video has captions turned off.
	Languages []TranscriptLanguage `json:"languages"`
}

// Batch is the status of a batch of transcripts.
type Batch struct {
	ID string `json:"batch_id"`
	// Status is "queued", "running", "completed" and so on.
	Status        string `json:"status"`
	Language      string `json:"language"`
	Timestamps    bool   `json:"timestamps"`
	Total         int    `json:"total"`
	Succeeded     int    `json:"succeeded"`
	Failed        int    `json:"failed"`
	Pending       int    `json:"pending"`
	WebhookStatus string `json:"webhook_status"`
	CreatedAt     string `json:"created_at"`
	CompletedAt   string `json:"completed_at"`
	ResultsURL    string `json:"results_url"`
	// WebhookSecret is returned once, when a webhook URL was given.
	WebhookSecret    string `json:"webhook_secret,omitempty"`
	IdempotentReplay bool   `json:"idempotent_replay,omitempty"`
	CreditsCharged   int    `json:"credits_charged,omitempty"`
	// Items and NextOffset are set by GetBatch. NextOffset is nil on the last page.
	Items      []BatchItem `json:"items,omitempty"`
	NextOffset *int        `json:"next_offset,omitempty"`
}

// BatchItem is one video's result in a batch.
type BatchItem struct {
	Position int    `json:"position"`
	VideoID  string `json:"video_id"`
	// Status is "pending", "succeeded" or "failed".
	Status    string `json:"status"`
	Charged   bool   `json:"charged"`
	ErrorCode string `json:"error_code,omitempty"`
	// Transcript is set only for succeeded items.
	Transcript *Transcript `json:"-"`
}

// UnmarshalJSON decodes the item and, when it carries a transcript, fills
// Transcript from the same object.
func (b *BatchItem) UnmarshalJSON(data []byte) error {
	type plain BatchItem
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	var probe struct {
		Text *string `json:"transcript"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	if probe.Text != nil {
		p.Transcript = new(Transcript)
		if err := json.Unmarshal(data, p.Transcript); err != nil {
			return err
		}
	}
	*b = BatchItem(p)
	return nil
}
