package latency_test

import (
	"fmt"
	"time"

	"github.com/hairglasses-oss/agent-latency-go/duration"
	"github.com/hairglasses-oss/agent-latency-go/nanos"
)

func Example() {
	tracker := duration.NewLatencyTracker(500)
	for _, ms := range []int{10, 20, 30, 40, 50} {
		tracker.Record(time.Duration(ms) * time.Millisecond)
	}
	snap := tracker.Snapshot()
	fmt.Println(snap.Count, snap.Min, snap.P50, snap.Max, tracker.VerifyCeilingP95(100*time.Millisecond))
	// Output: 5 10ms 30ms 50ms true
}

func Example_nanos() {
	tracker := nanos.NewLatencyTracker(3)
	for i := int64(1); i <= 5; i++ {
		tracker.Record(i)
	}
	fmt.Println(tracker.Count(), tracker.Percentile(0), tracker.P50())
	// Output: 3 3 4
}
