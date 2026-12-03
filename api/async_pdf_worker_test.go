package main

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/rinspacehq/rinspace-renderer/api/internal/operational"
)

func TestPDFWorkerReopensSchedulerAfterConnectionLoss(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	runPDFWorker(ctx, operational.New(io.Discard), "typst-pdf", time.Millisecond, func(context.Context) error {
		calls++
		if calls == 1 {
			return errors.New("scheduler connection closed")
		}
		cancel()
		return nil
	})
	if calls != 2 {
		t.Fatalf("expected a new worker run after scheduler failure, got %d", calls)
	}
}
