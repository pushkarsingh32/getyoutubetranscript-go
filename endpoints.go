package getyoutubetranscript

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// SearchOptions are the optional parameters of Search.
type SearchOptions struct {
	// Type is "video" (default) or "channel".
	Type string
	// Country is a two-letter region code such as "us".
	Country string
	// Language is a result language hint such as "en".
	Language string
	// Limit is the maximum number of results on this page. Zero means the
	// API default.
	Limit int
	// PageToken continues a previous search. Pass the previous page's
	// ContinuationToken; query may then be empty.
	PageToken string
}

// Search searches YouTube for videos or channels.
func (c *Client) Search(ctx context.Context, query string, opts *SearchOptions) (*SearchResults, error) {
	q := url.Values{}
	if query != "" {
		q.Set("q", query)
	}
	if opts != nil {
		setIf(q, "type", opts.Type)
		setIf(q, "country", opts.Country)
		setIf(q, "language", opts.Language)
		setIf(q, "page_token", opts.PageToken)
		if opts.Limit > 0 {
			q.Set("limit", strconv.Itoa(opts.Limit))
		}
	}
	if q.Get("q") == "" && q.Get("page_token") == "" {
		return nil, errMissing("query")
	}
	var out SearchResults
	if err := c.get(ctx, "/search", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PlaylistVideos returns one page of a playlist. playlist is a playlist ID or
// URL. Pass the returned ContinuationToken as continuation to get the next
// page; leave continuation empty for the first page.
func (c *Client) PlaylistVideos(ctx context.Context, playlist, continuation string) (*PlaylistPage, error) {
	q := url.Values{}
	setIf(q, "list", playlist)
	setIf(q, "continuation", continuation)
	if playlist == "" && continuation == "" {
		return nil, errMissing("playlist")
	}
	var out PlaylistPage
	if err := c.get(ctx, "/playlist", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ChannelVideosOptions are the optional parameters of ChannelVideos.
type ChannelVideosOptions struct {
	// Tab is "videos" (default), "shorts" or "streams". First page only.
	Tab string
	// Sort is "latest" (default), "popular" or "oldest". First page only.
	Sort string
	// Continuation is the previous page's ContinuationToken. When set, channel
	// may be empty.
	Continuation string
}

// ChannelVideos returns one page of a channel's uploads. channel is an
// @handle, a channel URL or a UC... channel ID.
func (c *Client) ChannelVideos(ctx context.Context, channel string, opts *ChannelVideosOptions) (*ChannelVideosPage, error) {
	q := url.Values{}
	setIf(q, "channel", channel)
	if opts != nil {
		setIf(q, "tab", opts.Tab)
		setIf(q, "sort", opts.Sort)
		setIf(q, "continuation", opts.Continuation)
	}
	if q.Get("channel") == "" && q.Get("continuation") == "" {
		return nil, errMissing("channel")
	}
	var out ChannelVideosPage
	if err := c.get(ctx, "/channel/videos", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VideoDetails returns the metadata of a video. video is a URL or video ID.
func (c *Client) VideoDetails(ctx context.Context, video string) (*VideoDetails, error) {
	if video == "" {
		return nil, errMissing("video")
	}
	var out VideoDetails
	if err := c.get(ctx, "/video", url.Values{"v": {video}}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Comments returns one page of a video's comments, top comments first. Pass
// the previous page's ContinuationToken as continuation for the next page.
// A 404 with code COMMENTS_DISABLED means comments are off.
func (c *Client) Comments(ctx context.Context, video, continuation string) (*CommentsPage, error) {
	if video == "" {
		return nil, errMissing("video")
	}
	q := url.Values{"v": {video}}
	setIf(q, "continuation", continuation)
	var out CommentsPage
	if err := c.get(ctx, "/video/comments", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCredits returns the credit balance and plan of the account behind the
// API key. The call itself costs no credits.
func (c *Client) GetCredits(ctx context.Context) (*Credits, error) {
	var out Credits
	if err := c.get(ctx, "/credits", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TranscriptLanguages lists the caption languages a video offers, so one can
// be picked before calling GetTranscript. video is a YouTube URL or an
// 11-character video ID.
//
// A video with captions turned off is not an error: the result has an empty
// Languages list and a nil DefaultLanguageCode. That answer is charged like
// any other successful call.
func (c *Client) TranscriptLanguages(ctx context.Context, video string) (*TranscriptLanguages, error) {
	if strings.TrimSpace(video) == "" {
		return nil, errMissing("video")
	}
	var out TranscriptLanguages
	if err := c.get(ctx, "/transcript/languages", url.Values{"v": {video}}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func setIf(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}
