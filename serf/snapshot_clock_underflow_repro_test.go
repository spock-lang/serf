package serf

import (
	"io"
	"log"
	"math"
	"path/filepath"
	"testing"
)

func TestSnapshotterUpdateClockZeroDoesNotUnderflow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "serf.snapshot")
	discardLog := log.New(io.Discard, "", 0)

	var clock LamportClock // initial Time() == 0
	shutdownCh := make(chan struct{})
	_, snap, err := NewSnapshotter(path, 1024, false, discardLog, &clock, nil, shutdownCh)
	if err != nil {
		t.Fatalf("NewSnapshotter: %v", err)
	}

	// Shut down immediately while clock.Time() is still 0.
	close(shutdownCh)
	snap.Wait()

	if snap.LastClock() == math.MaxUint64 {
		t.Fatalf("Snapshotter.updateClock underflowed uint64(0)-1 to MaxUint64 (%d)", snap.LastClock())
	}

	// Reopen snapshot and verify replayed clock is 0, not MaxUint64.
	shutdownCh2 := make(chan struct{})
	_, snap2, err := NewSnapshotter(path, 1024, false, discardLog, &clock, nil, shutdownCh2)
	if err != nil {
		t.Fatalf("reopen NewSnapshotter: %v", err)
	}
	defer func() {
		close(shutdownCh2)
		snap2.Wait()
	}()
	if snap2.LastClock() != 0 {
		t.Fatalf("replayed LastClock() = %d, want 0", snap2.LastClock())
	}
}
