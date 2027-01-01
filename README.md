# getyoutubetranscript-go

A small Go client for the [GetYouTubeTranscript](https://getyoutubetranscript.com) API. Standard library only.

It covers transcripts (with timestamps, translation and AI transcripts), YouTube search, playlist and channel video lists, video details, comments, and batches of up to 100 videos.

Full API reference: [getyoutubetranscript.com/docs](https://getyoutubetranscript.com/docs).

## Install

```
go get github.com/pushkarsingh32/getyoutubetranscript-go
```

Create an API key in your account on [getyoutubetranscript.com](https://getyoutubetranscript.com). The client sends it as `Authorization: Bearer <key>`.

## Examples

### Get a transcript with timestamps

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	gyt "github.com/pushkarsingh32/getyoutubetranscript-go"
)

func main() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	t, err := client.GetTranscript(context.Background(), "dQw4w9WgXcQ", &gyt.TranscriptOptions{
		Lang:       "en",
		Timestamps: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(t.Title, t.WordCount)
	if len(t.Segments) > 0 {
		fmt.Println(t.Segments[0].Start, t.Segments[0].Text)
	}
}
```

`video` can be a watch URL, a youtu.be or Shorts link, or an 11-character video ID. Set `Translate: "es"` to translate the transcript.

### Videos with no captions

`ModeAuto` uses captions when the video has them and otherwise makes an AI transcript from the audio. That can take a while, so use `GetTranscriptWait`, which polls until the job is done:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

t, err := client.GetTranscriptWait(ctx, "dQw4w9WgXcQ", &gyt.TranscriptOptions{Mode: gyt.ModeAuto}, 0)
```

If you would rather poll yourself, `GetTranscript` returns a `*gyt.JobPendingError` while the job runs. Pass its `Job.ID` to `GetTranscriptJob`.

`GetTranscriptWait` retries temporary poll errors (429, 502, 503, 504) until the context ends. A failed job is final and ends the wait at once: the API answers it with an error status such as 502 `AI_FAILED` and the job in the body. If the wait ends early, the error is a `*gyt.JobWaitError`: `gyt.JobID(err)` returns the job ID so you can read the result later with `GetTranscriptJob`, and `errors.Is(err, context.DeadlineExceeded)` still works.

### Search, lists, comments and batches

```go
res, _ := client.Search(ctx, "go concurrency", &gyt.SearchOptions{Limit: 5})
fmt.Println(len(res.VideoResults))

page, _ := client.PlaylistVideos(ctx, "PLillGF-RfqbYE6Ik_EuXA2iZFcE082B3s", "")
more, _ := client.PlaylistVideos(ctx, "", page.ContinuationToken) // next page
fmt.Println(len(more.Videos))

videos, _ := client.ChannelVideos(ctx, "@GoogleDevelopers", &gyt.ChannelVideosOptions{Sort: "popular"})
details, _ := client.VideoDetails(ctx, "dQw4w9WgXcQ")
comments, _ := client.Comments(ctx, "dQw4w9WgXcQ", "")
fmt.Println(len(videos.Videos), details.Title, len(comments.Comments))

batch, _ := client.CreateBatch(ctx, []string{"dQw4w9WgXcQ", "jNQXAC9IVRw"}, nil)
status, _ := client.GetBatch(ctx, batch.ID, 0, 20) // poll until status is "completed"
for _, item := range status.Items {
	if item.Transcript != nil {
		fmt.Println(item.VideoID, item.Transcript.Text)
	}
}
```

## Error handling

Any non-2xx answer is returned as `*gyt.APIError` with the HTTP `Status`, the API's `Code` and a `Message`. Helpers cover the common cases:

```go
_, err := client.GetTranscript(ctx, "dQw4w9WgXcQ", nil)

var apiErr *gyt.APIError
switch {
case gyt.IsRateLimited(err): // 429
	errors.As(err, &apiErr)
	// Some 429 answers carry no Retry-After, so keep a minimum back-off.
	time.Sleep(max(apiErr.RetryAfter, 2*time.Second))
case gyt.IsPaymentRequired(err): // 402: out of credits, see apiErr.UpgradeURL
case gyt.IsNotFound(err): // 404: no captions, or the video is unavailable
case err != nil:
	log.Fatal(err)
}
```

Network errors and cancelled contexts are returned as they are, so `errors.Is(err, context.DeadlineExceeded)` works.

## Options

```go
client := gyt.New(key,
	gyt.WithHTTPClient(&http.Client{Timeout: 30 * time.Second}),
	gyt.WithBaseURL("https://example.test/api/v1"), // for tests or a proxy
)
```

Every method takes a `context.Context` as its first argument. A `Client` is safe for concurrent use.

## License

MIT. See [LICENSE](LICENSE).
