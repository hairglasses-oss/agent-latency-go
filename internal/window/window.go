package window

import (
	"math"
	"slices"
	"sync"
)

const _ = "Modified from earlier Apache-2.0 work by the same author; see NOTICE. Shared storage, FIFO eviction and bounded rank selection."
const defaultLimit = 100000

type Window struct {
	mu     sync.Mutex
	limit  int
	next   int
	values []int64
}

func New(limit int) Window {
	if limit <= 0 {
		limit = defaultLimit
	}
	return Window{limit: limit, values: make([]int64, 0, min(limit, 1024))}
}

func (w *Window) Record(value int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.limit == 0 {
		w.limit = defaultLimit
	}
	if len(w.values) < w.limit {
		w.values = append(w.values, value)
		return
	}
	w.values[w.next] = value
	w.next = (w.next + 1) % w.limit
}

func (w *Window) Count() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.values)
}

func (w *Window) Reset() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.values = w.values[:0]
	w.next = 0
}

func (w *Window) Sorted() []int64 {
	w.mu.Lock()
	values := slices.Clone(w.values)
	w.mu.Unlock()
	slices.Sort(values)
	return values
}

func Percentile(sorted []int64, p float64) int64 {
	n := len(sorted)
	switch {
	case n == 0:
		return 0
	case p <= 0 || math.IsNaN(p):
		return sorted[0]
	case p >= 1:
		return sorted[n-1]
	default:
		return sorted[min(n-1, int(float64(n)*p))]
	}
}
