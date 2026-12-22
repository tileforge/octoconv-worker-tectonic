package main

import (
	"context"
	"testing"
	"time"

	"github.com/tileforge/octoconv/workerpreview"
)

type blockedPoster struct{ started, unblock chan struct{} }

func (b blockedPoster) Convert(context.Context, string, string, map[string]any) error {
	close(b.started)
	<-b.unblock
	return nil
}

func TestReserveCompletionTime(t *testing.T) {
	b := blockedPoster{make(chan struct{}), make(chan struct{})}
	defer close(b.unblock)
	w := workerpreview.New([]byte(`{"enabled":true,"format":"png","sizes":[128],"links":["https://files.test/a"]}`))
	task := conversionPreview{work: w, renderer: b, deadline: time.Now().Add(time.Minute), input: t.TempDir() + "/in"}
	if got := task.publish(t.Context(), time.Now().Add(4*time.Second), nil); got != nil {
		t.Fatal(got)
	}
	select {
	case <-b.started:
		t.Fatal("started during short lease")
	default:
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		task.publish(t.Context(), time.Now().Add(2*terminalReportTimeout+5*time.Second+400*time.Millisecond), nil)
	}()
	select {
	case <-b.started:
	case <-time.After(2 * time.Second):
		t.Fatal("did not start")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("renderer blocked primary completion")
	}
}
