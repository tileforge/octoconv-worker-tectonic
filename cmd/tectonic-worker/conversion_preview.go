package main

import (
	"context"
	"os"
	"time"

	"github.com/tileforge/octoconv-worker-tectonic/internal/convert"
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

// A blocked encoder or renderer may unwind after cancellation. Bound this
// work per process, and keep its private job directory until it exits.
var previewSlots = make(chan struct{}, 1)

func (p *conversionPreview) publish(ctx context.Context, lease time.Time, put func(context.Context, string, []byte, string) error) map[string]any {
	if p.work == nil || p.renderer == nil || p.deadline.IsZero() || ctx.Err() != nil {
		return nil
	}
	// Use only the lease already granted. Even if renewal fails, leave room
	// for both terminal report attempts and the scheduler's skew allowance.
	wait := min(30*time.Second, time.Until(p.deadline)-20*time.Second, time.Until(lease)-2*terminalReportTimeout-5*time.Second)
	if wait <= 0 {
		return nil
	}
	select {
	case previewSlots <- struct{}{}:
	default:
		return nil
	}
	active := *p
	p.dir = ""
	ctx, cancel := context.WithDeadline(ctx, active.deadline)
	defer cancel()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	done := make(chan map[string]any, 1)
	go func() {
		var receipts map[string]any
		defer func() {
			if recover() != nil {
				receipts = nil
			}
			active.cleanup()
			<-previewSlots
			done <- receipts
		}()
		active.work.Generate(convert.ForAutomaticPreview(ctx), active.input, active.renderer)
		receipts = active.work.Upload(ctx, put)
	}()
	select {
	case <-ctx.Done():
		return nil
	case <-timer.C:
		return nil
	case receipts := <-done:
		return receipts
	}
}

func (p *conversionPreview) cleanup() {
	if p.dir != "" {
		os.RemoveAll(p.dir)
	}
}
