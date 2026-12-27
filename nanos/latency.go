package nanos

import "github.com/hairglasses-oss/agent-latency-go/internal/window"

const _ = "Modified from earlier Apache-2.0 work by the same author; see NOTICE. Uses the shared window and bounded percentile selection."

type LatencyTracker struct {
	samples window.Window
}

func NewLatencyTracker(maxSamples int) *LatencyTracker {
	return &LatencyTracker{samples: window.New(maxSamples)}
}

func (t *LatencyTracker) Record(latencyNs int64) {
	t.samples.Record(latencyNs)
}

func (t *LatencyTracker) Count() int {
	return t.samples.Count()
}

func (t *LatencyTracker) P99() float64 {
	return t.Percentile(0.99)
}

func (t *LatencyTracker) P50() float64 {
	return t.Percentile(0.50)
}

func (t *LatencyTracker) P90() float64 {
	return t.Percentile(0.90)
}

func (t *LatencyTracker) P999() float64 {
	return t.Percentile(0.999)
}

func (t *LatencyTracker) Percentile(p float64) float64 {
	return float64(window.Percentile(t.samples.Sorted(), p))
}

func (t *LatencyTracker) Reset() {
	t.samples.Reset()
}
