package benchmark

import (
	"fmt"
	"strings"
)

// Error describes any benchmark that failed during a run. When several
// benchmarks fail, one Error is produced per benchmark, joined with
// errors.Join, so the caller can inspect Benchmarks on any element of the
// joined chain.
type Error struct {
	Benchmarks []BenchmarkFailure
}

// BenchmarkFailure describes a single failed benchmark.
type BenchmarkFailure struct {
	BenchmarkName string
	Message       string
	Output        string
}

func (e *Error) Error() string {
	if len(e.Benchmarks) == 1 {
		f := e.Benchmarks[0]
		return fmt.Sprintf("benchmark %s failed: %s", f.BenchmarkName, f.Message)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d benchmarks failed:", len(e.Benchmarks)))
	for _, f := range e.Benchmarks {
		sb.WriteString(fmt.Sprintf("\n  %s: %s", f.BenchmarkName, f.Message))
	}
	return sb.String()
}
