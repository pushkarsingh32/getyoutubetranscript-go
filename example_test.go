package getyoutubetranscript_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	gyt "github.com/pushkarsingh32/getyoutubetranscript-go"
)

func ExampleClient_GetTranscript() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	t, err := client.GetTranscript(context.Background(), "dQw4w9WgXcQ", &gyt.TranscriptOptions{
		Lang:       "en",
		Timestamps: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(t.Title, len(t.Segments))
}

func ExampleClient_GetTranscriptWait() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// ModeAuto uses captions when they exist and otherwise makes an AI
	// transcript, polling until it is ready.
	t, err := client.GetTranscriptWait(ctx, "dQw4w9WgXcQ", &gyt.TranscriptOptions{Mode: gyt.ModeAuto}, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(t.CaptionType, t.WordCount)
}

func ExampleClient_Search() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	res, err := client.Search(context.Background(), "go concurrency patterns", &gyt.SearchOptions{Limit: 5})
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range res.VideoResults {
		fmt.Println(v.VideoID, v.Title)
	}
}

func ExampleClient_CreateBatch() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))
	ctx := context.Background()

	b, err := client.CreateBatch(ctx, []string{"dQw4w9WgXcQ", "https://youtu.be/jNQXAC9IVRw"}, nil)
	if err != nil {
		log.Fatal(err)
	}
	// Later: read the results, 20 items at a time.
	page, err := client.GetBatch(ctx, b.ID, 0, 20)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(page.Status, page.Succeeded, page.Failed)
}

func ExampleClient_GetCredits() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	credits, err := client.GetCredits(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(credits.TotalCreditsLeft, credits.Plan, credits.RateLimitPerMinute)
}

func ExampleClient_TranscriptLanguages() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	langs, err := client.TranscriptLanguages(context.Background(), "dQw4w9WgXcQ")
	if err != nil {
		log.Fatal(err)
	}
	if len(langs.Languages) == 0 {
		fmt.Println("captions are turned off")
		return
	}
	for _, l := range langs.Languages {
		fmt.Println(l.LanguageCode, l.Name, l.CaptionType)
	}
}

func ExampleIsRateLimited() {
	client := gyt.New(os.Getenv("GYT_API_KEY"))

	_, err := client.VideoDetails(context.Background(), "dQw4w9WgXcQ")
	var apiErr *gyt.APIError
	switch {
	case gyt.IsRateLimited(err):
		errors.As(err, &apiErr)
		time.Sleep(apiErr.RetryAfter)
	case gyt.IsPaymentRequired(err):
		fmt.Println("out of credits")
	case gyt.IsNotFound(err):
		fmt.Println("video unavailable")
	}
}
