package latency_test

import (
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	duration "github.com/hairglasses-oss/agent-latency-go/duration"
	nanos "github.com/hairglasses-oss/agent-latency-go/nanos"
)

func TestEviction(t *testing.T) {
	d := duration.NewLatencyTracker(3)
	n := nanos.NewLatencyTracker(3)
	for i := 1; i <= 12; i++ {
		d.Record(time.Duration(i))
		n.Record(int64(i))
		want := max(1, i-2)
		if got := d.Snapshot().Min; got != time.Duration(want) {
			t.Errorf("after %d records duration min = %d, want %d", i, got, want)
		}
		if got := n.Percentile(0); got != float64(want) {
			t.Errorf("after %d records nanos min = %v, want %d", i, got, want)
		}
	}
	if n.Count() != 3 || d.Snapshot().Count != 3 {
		t.Fatal("window exceeded capacity")
	}
}

func TestMeanOverflow(t *testing.T) {
	d := duration.NewLatencyTracker(3)
	d.Record(math.MaxInt64)
	d.Record(math.MaxInt64 - 2)
	d.Record(math.MaxInt64 - 1)
	if got := d.Snapshot().Mean; got != math.MaxInt64-1 {
		t.Fatalf("mean = %v", got)
	}
}

func TestZeroValue(t *testing.T) {
	var d duration.LatencyTracker
	var n nanos.LatencyTracker
	d.Record(9)
	n.Record(9)
	if d.Snapshot().Max != 9 || n.P99() != 9 {
		t.Fatal("zero-value tracker lost its first sample")
	}
}

func TestSummary(t *testing.T) {
	d := duration.NewLatencyTracker(0)
	n := nanos.NewLatencyTracker(0)
	if !d.VerifyCeilingP95(0) || d.Snapshot() != (duration.LatencySnapshot{}) || n.P50() != 0 {
		t.Fatal("unexpected empty sample")
	}
	for i := 99; i >= 0; i-- {
		d.Record(time.Duration(i))
		n.Record(int64(i))
	}
	want := duration.LatencySnapshot{Count: 100, Max: 99, Mean: 49, P50: 50, P90: 90, P95: 95, P99: 99}
	if got := d.Snapshot(); got != want || !d.VerifyCeilingP95(95) || d.VerifyCeilingP95(94) {
		t.Fatalf("snapshot = %+v", got)
	}
	if n.P50() != 50 || n.P90() != 90 || n.P99() != 99 || n.P999() != 99 || n.Percentile(1) != 99 {
		t.Fatal("unexpected percentile")
	}
	d.Reset()
	n.Reset()
	d.Record(-7)
	n.Record(-7)
	if d.Snapshot().Min != 0 || n.Percentile(0) != -7 || n.Count() != 1 {
		t.Fatal("reset or negative sample semantics changed")
	}
}

func TestPercentileBounds(t *testing.T) {
	n := nanos.NewLatencyTracker(2)
	n.Record(3)
	n.Record(4)
	if n.Percentile(-1) != 3 || n.Percentile(math.NaN()) != 3 || n.Percentile(math.Inf(1)) != 4 {
		t.Fatal("unexpected percentile bounds")
	}
}

func TestRecordSince(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := duration.NewLatencyTracker(2)
		now := time.Now()
		if d.RecordSince(0) != 0 || d.Snapshot().Count != 0 {
			t.Fatal("invalid timestamp recorded")
		}
		if d.RecordSince(now.Add(time.Second).UnixNano()) != 0 {
			t.Fatal("future timestamp recorded as nonzero")
		}
		time.Sleep(time.Second)
		if d.RecordSince(now.UnixNano()) != time.Second || d.Snapshot().Count != 2 {
			t.Fatal("duration differs")
		}
	})
}

func TestConcurrentSnapshots(t *testing.T) {
	d := duration.NewLatencyTracker(8)
	n := nanos.NewLatencyTracker(8)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 100 {
				d.Record(time.Duration(i))
				n.Record(int64(i))
				if d.Snapshot().Count > 8 || n.P99() > 7 {
					t.Error("invalid sample")
				}
				if i == 0 {
					d.Reset()
					n.Reset()
				}
			}
		})
	}
	wg.Wait()
}
