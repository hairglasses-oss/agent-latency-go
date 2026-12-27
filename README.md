# agent-latency-go

[![CI](https://github.com/hairglasses-oss/agent-latency-go/actions/workflows/ci.yml/badge.svg)](https://github.com/hairglasses-oss/agent-latency-go/actions/workflows/ci.yml)

Keep the most recent latency samples in memory and query exact percentiles of that window. Go 1.25 or later, standard library only.

## Install

```sh
go get github.com/hairglasses-oss/agent-latency-go
```

## Usage

Use the `duration` package when measuring elapsed time. It clamps negative samples to zero and returns a snapshot with count, minimum, mean, P50, P90, P95, P99 and maximum.

```go
package metrics

import (
    "time"

    "github.com/hairglasses-oss/agent-latency-go/duration"
)

var latency = duration.NewLatencyTracker(500)

func Observe(start time.Time) bool {
    latency.Record(time.Since(start))
    return latency.VerifyCeilingP95(100 * time.Millisecond)
}
```

Use `github.com/hairglasses-oss/agent-latency-go/nanos` for signed `int64` nanosecond samples. Its `NewLatencyTracker` preserves signed values and returns percentiles as `float64`. Both packages support concurrent calls. Never copy a tracker after use.

Each tracker retains 100,000 samples by default, including its zero value. A positive constructor argument overrides the capacity. Recording takes amortized constant time. Reads that need percentiles copy the window under lock and sort the copy after releasing the lock. Each rank uses the zero-based index `floor(n × p)`, clamped to the available indices. Empty windows return zero and pass the P95 ceiling. A NaN percentile returns the minimum.

## Status and limits

- Samples live in memory only. Nothing is persisted and nothing is shared between processes.
- The window is bounded by sample count, not by time. Old samples leave only when newer ones push them out or when `Reset` is called.
- Percentiles are exact ranks over the current window, with no interpolation, histogram buckets or approximation.
- Each percentile read copies and sorts the whole window.
- There is no export format, such as Prometheus or OpenTelemetry.
- The `nanos` percentile methods return `float64`, so sample values above 2^53 lose precision there.
- The API is not frozen.

## Verification

Run `go vet ./...`, `go test -race ./...` and `go test -coverpkg=./... .`. The root tests exercise both adapters, concurrent snapshots and reset, eviction, arithmetic overflow and timestamp handling.

## How it was built

The owner designed the packages and directed AI coding agents to write most of the code. The CI checks (gofmt, `go vet`, race-enabled tests and `govulncheck`) gate every change.

## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE), which document the two upstream implementations and modifications.
