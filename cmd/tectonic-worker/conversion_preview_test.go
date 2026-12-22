package main

import (
	"context"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tileforge/octoconv-worker-tectonic/internal/convert"

	"github.com/tileforge/octoconv/workerpreview"
)

type testPoster struct{}

func (testPoster) Convert(_ context.Context, _, out string, _ map[string]any) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, image.NewRGBA(image.Rect(0, 0, 96, 96)))
}

func TestConversionPreviewExtension(t *testing.T) {
	var a assignmentJSON
	raw := []byte(`{"extensions":{"preview":{"enabled":true,"sizes":[128],"format":"png","links":["https://files.test/optional"]}}}`)
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	work := workerpreview.New(a.Extensions["preview"])
	if work == nil {
		t.Fatal("plan missing")
	}
	work.Generate(t.Context(), filepath.Join(t.TempDir(), "source"), testPoster{})
	uploads := 0
	ext := work.Upload(t.Context(), func(_ context.Context, href string, body []byte, mime string) error {
		uploads++
		if href != "https://files.test/optional" || mime != "image/png" || len(body) == 0 {
			t.Fatal("unexpected preview")
		}
		return nil
	})
	data, err := json.Marshal(completeJSON{Extensions: ext})
	if err != nil {
		t.Fatal(err)
	}
	var message struct {
		Extensions struct{ Previews []struct{ Ordinal int } }
	}
	if err := json.Unmarshal(data, &message); err != nil || uploads != 1 || len(message.Extensions.Previews) != 1 || message.Extensions.Previews[0].Ordinal != 1 {
		t.Fatalf("missing receipt: %s", data)
	}
}

func (testPoster) Pairs() []convert.Pair { return nil }

func TestPreviewRespectsEngineDeadline(t *testing.T) {
	for _, tc := range []struct {
		limit   time.Duration
		uploads int
	}{{time.Second, 0}, {time.Minute, 1}} {
		c := protocolClient{engineLimit: tc.limit, operation: convert.OperationConvert}
		c.lookupOp = func(string, string, string) (convert.Converter, bool) { return testPoster{}, true }
		work := workerpreview.New([]byte(`{"enabled":true,"sizes":[128],"format":"png","links":["https://files.test/optional"]}`))
		pending := conversionPreview{work: work}
		defer pending.cleanup()
		primary, err := c.convert(t.Context(), "png", "jpg", []byte("fixture"), nil, time.Now().Add(time.Minute), 1<<20, nil, &pending)
		if err != nil || len(primary) == 0 {
			t.Fatalf("missing primary: %v", err)
		}
		uploaded := 0
		pending.publish(t.Context(), time.Now().Add(time.Minute), func(context.Context, string, []byte, string) error { uploaded++; return nil })
		if uploaded != tc.uploads {
			t.Fatalf("engine limit %v: got %d preview uploads, want %d", tc.limit, uploaded, tc.uploads)
		}
	}
}
