package duration

import (
	"math/bits"
	"time"

	"github.com/hairglasses-oss/agent-latency-go/internal/window"
)

const _ = "Modified from earlier Apache-2.0 work by the same author; see NOTICE. Uses the shared window and an overflow-safe mean."

type LatencySnapshot struct {
	Count int           `json:"count"`
	Min   time.Duration `json:"min"`
	Mean  time.Duration `json:"mean"`
	P50   time.Duration `json:"p50"`
	P90   time.Duration `json:"p90"`
	P95   time.Duration `json:"p95"`
	P99   time.Duration `json:"p99"`
	Max   time.Duration `json:"max"`
}

type LatencyTracker struct {
	samples window.Window
}

func NewLatencyTracker(maxSamples int) *LatencyTracker {
	return &LatencyTracker{samples: window.New(maxSamples)}
}

func (l *LatencyTracker) Record(d time.Duration) {
	l.samples.Record(int64(max(0, d)))
}

func (l *LatencyTracker) RecordSince(timestampNs int64) time.Duration {
	if timestampNs <= 0 {
		return 0
	}
	d := time.Duration(max(0, time.Now().UnixNano()-timestampNs))
	l.Record(d)
	return d
}

func (l *LatencyTracker) Snapshot() LatencySnapshot {
	values := l.samples.Sorted()
	n := len(values)
	if n == 0 {
		return LatencySnapshot{}
	}
	var hi, lo uint64
	for _, value := range values {
		sum, carry := bits.Add64(lo, uint64(value), 0)
		lo = sum
		hi += carry
	}
	mean, _ := bits.Div64(hi, lo, uint64(n))
	return LatencySnapshot{
		Count: n,
		Min:   time.Duration(values[0]),
		Mean:  time.Duration(mean),
		P50:   time.Duration(window.Percentile(values, 0.50)),
		P90:   time.Duration(window.Percentile(values, 0.90)),
		P95:   time.Duration(window.Percentile(values, 0.95)),
		P99:   time.Duration(window.Percentile(values, 0.99)),
		Max:   time.Duration(values[n-1]),
	}
}

func (l *LatencyTracker) VerifyCeilingP95(ceiling time.Duration) bool {
	snap := l.Snapshot()
	return snap.Count == 0 || snap.P95 <= ceiling
}

func (l *LatencyTracker) Reset() {
	l.samples.Reset()
}
