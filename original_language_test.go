package getyoutubetranscript

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

// A dubbed video as the API answers it, with the text shortened: the English
// dub of a Japanese video, and the same as a batch item.
const (
	dubFields = `"video_id":"ADYYGLTV6oI","language_code":"en-US","requested_language":"en","caption_type":"auto","automatic_caption_languages":["en-US","ja"],"original_language":"ja","title":"t","transcript":"Hello, this is Osuma.","word_count":4`
	dubJSON   = `{"success":true,"data":{` + dubFields + `,"cached":true}}`
	batchJSON = `{"success":true,"data":{"batch_id":"b1","status":"completed","items":[{"position":0,"status":"succeeded","charged":true,` + dubFields + `}]}}`
)

func checkDub(t *testing.T, got *Transcript) {
	t.Helper()
	if got.OriginalLanguage != "ja" {
		t.Errorf("OriginalLanguage = %q, want ja", got.OriginalLanguage)
	}
	if want := []string{"en-US", "ja"}; !reflect.DeepEqual(got.AutomaticCaptionLanguages, want) {
		t.Errorf("AutomaticCaptionLanguages = %v, want %v", got.AutomaticCaptionLanguages, want)
	}
}

func TestOriginalLanguage(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("language"); got != "original" {
			t.Errorf("language = %q, want original", got)
		}
		writeJSON(w, 200, dubJSON)
	})
	got, err := c.GetTranscript(context.Background(), "ADYYGLTV6oI", &TranscriptOptions{Lang: LangOriginal})
	if err != nil {
		t.Fatal(err)
	}
	checkDub(t, got)
}

func TestOriginalLanguageInBatchItem(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, batchJSON) })
	got, err := c.GetBatch(context.Background(), "b1", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Transcript == nil {
		t.Fatalf("items = %+v, want one with a transcript", got.Items)
	}
	checkDub(t, got.Items[0].Transcript)
}
