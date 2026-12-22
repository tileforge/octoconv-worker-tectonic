package convert

import (
	"slices"
	"testing"
)

func TestAutomaticPageLimit(t *testing.T) {
	args := []string{"-png", "-scale-to", "1280", "source.pdf", "poster"}
	if got := previewPageArgs(t.Context(), args...); !slices.Equal(got, args) {
		t.Fatal(got)
	}
	got := previewPageArgs(ForAutomaticPreview(t.Context()), args...)
	if !slices.Equal(got, append([]string{"-l", "8"}, args...)) {
		t.Fatal(got)
	}
}
