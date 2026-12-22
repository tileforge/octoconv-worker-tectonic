package convert

import (
	"context"
	"strconv"
)

type automaticKey struct{}

// ForAutomaticPreview bounds optional work without changing explicit render jobs.
func ForAutomaticPreview(ctx context.Context) context.Context {
	return context.WithValue(ctx, automaticKey{}, true)
}

const automaticMaxPages = 8

func previewPageArgs(ctx context.Context, args ...string) []string {
	if ctx.Value(automaticKey{}) == true {
		return append([]string{"-l", strconv.Itoa(automaticMaxPages)}, args...)
	}
	return args
}
