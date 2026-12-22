package main

import (
	"context"
	"os"
	"time"

	"github.com/tileforge/octoconv/workerpreview"
)

// Keep the input and attachments until the primary PUT succeeds. The engine
// deadline is absolute and includes the time spent delivering that result.
type conversionPreview struct {
	work       *workerpreview.Work
	renderer   workerpreview.Renderer
	dir, input string
	deadline   time.Time
}

func (p conversionPreview) publish(ctx context.Context, put func(context.Context, string, []byte, string) error) map[string]any {
	if p.work == nil || p.renderer == nil || p.deadline.IsZero() {
		return nil
	}
	ctx, cancel := context.WithDeadline(ctx, p.deadline)
	defer cancel()
	p.work.Generate(ctx, p.input, p.renderer)
	return p.work.Upload(ctx, put)
}

func (p *conversionPreview) cleanup() {
	if p.dir != "" {
		os.RemoveAll(p.dir)
	}
}
