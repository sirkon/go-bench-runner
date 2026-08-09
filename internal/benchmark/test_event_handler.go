package benchmark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/sirkon/errors"
)

type testEvent struct {
	Time    time.Time `json:"Time"`
	Action  string    `json:"Action"`
	Package string    `json:"Package"`
	Test    string    `json:"Test"`
	Output  string    `json:"Output"`
	Elapsed float64   `json:"Elapsed"`
}

// stage is the FSM stage of the whole run: we wait for the "start" action,
// then collect the goos/arch/pkg/cpu header until the first "run" action, then
// collect benchmark output until the whole run finishes.
type stage int

const (
	awaiting stage = iota
	starting
	running
)

// benchmarkState tracks a single opened benchmark: the output collected since
// its "run" action and whether it has been finished (saved to the result or
// registered as a failure).
type benchmarkState struct {
	name   string
	output strings.Builder
	done   bool
}

type testEventHandler struct {
	result RunResult

	stage stage

	stack []*benchmarkState

	// failures in the order they were closed.
	failures []BenchmarkFailure

	inProgressBuf            []byte
	lastInProgressVisibleLen int
}

func (t *testEventHandler) Write(p []byte) (n int, err error) {
	for line := range bytes.SplitSeq(p, nl) {
		if len(line) == 0 {
			continue
		}

		var te testEvent
		if err := json.Unmarshal(line, &te); err != nil {
			return 0, errors.Wrap(err, "unmarshal test event")
		}

		switch te.Action {
		case "run":
			t.handleRun(te.Test)
		case "start":
			if t.stage == awaiting {
				t.stage = starting
			}
		case "output":
			t.handleOutput(te)
		case "pass":
			t.handlePass(te.Elapsed)
		case "fail":
			t.handleFail(te.Test, te.Elapsed)
		}
	}

	return len(p), nil
}

// failure returns a typed Error describing every benchmark that failed, or nil
// when all benchmarks passed.
func (t *testEventHandler) failure() error {
	if len(t.failures) == 0 {
		return nil
	}

	return &Error{Benchmarks: t.failures}
}

// top returns the currently open benchmark at the top of the stack, or nil.
func (t *testEventHandler) top() *benchmarkState {
	if len(t.stack) == 0 {
		return nil
	}
	return t.stack[len(t.stack)-1]
}

// handleRun processes a "run" action: it is the start of a new benchmark, and
// the start marker by which the previous unclosed benchmark is finished.
func (t *testEventHandler) handleRun(name string) {
	top := t.top()
	if top != nil && !top.done {
		if !strings.HasPrefix(name, top.name) {
			// The new benchmark is not a child of the top one: scan the
			// collected output for a result, save it, and close the top.
			t.finishUnclosed(top)
		}
	}

	// Start a new benchmark on top of the stack.
	t.stack = append(t.stack, &benchmarkState{name: name})
	t.stage = running

	t.outputInProgress(style.wip.Styled(name))
}

// finishUnclosed scans the benchmark's collected output for a result, saves it
// (or discards the benchmark if there is none) and pops it off the stack.
func (t *testEventHandler) finishUnclosed(b *benchmarkState) {
	b.done = true
	if res, ok := parseBenchmarkResult(b.name, b.output.String()); ok {
		t.result.Results = append(t.result.Results, res)
	}

	// Remove the now-closed benchmark from the stack (it is the top).
	t.stack = t.stack[:len(t.stack)-1]
}

// finishAll closes all open benchmarks as successful. Used on the "pass"
// action. A failed "fail" action closes all of them, registering only the ones
// that had collected failure output.
func (t *testEventHandler) finishAll(success bool) {
	for len(t.stack) > 0 {
		top := t.top()
		if top.done {
			t.stack = t.stack[:len(t.stack)-1]
			continue
		}
		top.done = true
		if success {
			t.finishUnclosed(top)
		} else {
			t.finishFailed(top)
		}
	}
}

// finishFailed closes an unclosed benchmark as failed: the collected output
// becomes a BenchmarkFailure unless it has nothing informative to report.
func (t *testEventHandler) finishFailed(b *benchmarkState) {
	out := strings.TrimSpace(b.output.String())
	if out == "" {
		// Benchmark that doesn't have any output is discarded.
		return
	}

	msg := firstMessageLine(b.name, out)
	if msg == "" {
		// Nothing left but markers — nothing informative to report.
		return
	}

	t.failures = append(t.failures, BenchmarkFailure{
		BenchmarkName: b.name,
		Message:       msg,
		Output:        out,
	})

	t.stack = t.stack[:len(t.stack)-1]
}

// handlePass processes the final "pass" action: it urgent-closes (finish-
// unclosed) every open benchmark as successful and reports the passed run.
func (t *testEventHandler) handlePass(elapsed float64) {
	t.finishAll(true)
	t.outputInProgress(style.happy.Styled(fmt.Sprintf("benchmarks passed in %f seconds\n", elapsed)))
}

// handleFail processes a "fail" action.
func (t *testEventHandler) handleFail(test string, elapsed float64) {
	t.outputInProgress("")

	if test != "" {
		// Close the currently running benchmark and register it for error
		// delivery with its collected output.
		top := t.top()
		if top != nil && !top.done {
			top.done = true
			t.finishFailed(top)
		}
		return
	}

	// Empty/missing "Benchmark": the run is over. Urgent-close (finish-
	// unclosed) ALL currently running benchmarks as SUCCESSFUL — there are
	// no per-benchmark fail events for them.
	t.finishAll(true)
	t.outputInProgress(style.failed.Styled(fmt.Sprintf("benchmarking failed after %f seconds\n", elapsed)))
}

func (t *testEventHandler) handleOutput(te testEvent) {
	switch t.stage {
	case awaiting:
		// Do nothing — wait for the "start" action.
		return
	case starting:
		// Extract os/arch/package/cpu info from package-level output.
		t.handlePackageOutput(te.Output)
		return
	case running:
		if te.Test != "" {
			// Benchmark output: collect it for the currently open benchmark
			// matching this test, filtering out the predictable noise.
			b, ok := t.collectFor(te.Test)
			if ok {
				line := strings.TrimRight(te.Output, "\n")
				if benchOutputNoise(line) {
					return
				}
				b.output.WriteString(te.Output)
			}
		}
		return
	}
}

// collectFor returns the open benchmark whose name strictly matches the test.
func (t *testEventHandler) collectFor(test string) (*benchmarkState, bool) {
	for i := len(t.stack) - 1; i >= 0; i-- {
		b := t.stack[i]
		if !b.done && b.name == test {
			return b, true
		}
	}
	return nil, false
}

// benchOutputNoise reports whether a benchmark output line is a predictable
// marker that carries no information about the benchmark itself.
func benchOutputNoise(line string) bool {
	trimmed := strings.TrimSpace(line)
	switch {
	case trimmed == "":
		return true
	case strings.HasPrefix(trimmed, "=== RUN"):
		return true
	case trimmed == "--- FAIL":
		return true
	case strings.HasPrefix(trimmed, "--- FAIL:"):
		return true
	case trimmed == "FAIL":
		return true
	case strings.HasPrefix(trimmed, "FAIL\t"):
		return true
	case trimmed == "exit status 1":
		return true
	case strings.HasPrefix(trimmed, "PASS"):
		return true
	case strings.HasPrefix(trimmed, "ok  \t"):
		return true
	}
	return false
}

func (t *testEventHandler) handlePackageOutput(out string) {
	k, v, ok := strings.Cut(strings.TrimSpace(out), ":")
	if !ok {
		return
	}

	switch k {
	case "goos":
		t.result.OS = strings.TrimSpace(v)
	case "goarch":
		t.result.Arch = strings.TrimSpace(v)
	case "pkg":
		t.result.Package = strings.TrimSpace(v)
	case "cpu":
		t.result.CPU = strings.TrimSpace(v)
	}
}

// parseBenchmarkResult scans the collected output of a finished benchmark for
// the benchmark result line (the one with the "ns/op" measurement).
func parseBenchmarkResult(name string, out string) (Result, bool) {
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Benchmark") || !strings.Contains(trimmed, "ns/op") {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) < 4 || len(fields)%2 != 0 {
			continue
		}

		iterations, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}

		res := Result{
			Name:       name,
			Iterations: iterations,
		}
		for i := 2; i+1 < len(fields); i += 2 {
			switch fields[i+1] {
			case "ns/op":
				ns, err := strconv.ParseFloat(fields[i], 64)
				if err != nil {
					continue
				}
				res.NsPerOp = time.Duration(ns)
			case "B/op":
				b, err := strconv.ParseInt(fields[i], 10, 64)
				if err != nil {
					continue
				}
				res.BytesPerOp = b
				res.HasMem = true
			case "allocs/op":
				a, err := strconv.Atoi(fields[i])
				if err != nil {
					continue
				}
				res.AllocsPerOp = a
				res.HasAllocs = true
			}
		}

		// Use the name from the result line if it differs (it carries the
		// GOMAXPROCS suffix which went through benchName before, but here
		// the state name is the canonical one).
		return res, true
	}

	return Result{}, false
}

// firstMessageLine returns the first line of the output that is not a
// predictable noise marker or the bare benchmark name line. Such a line is the
// "message" of the failure.
func firstMessageLine(name string, out string) string {
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || benchOutputNoise(line) {
			continue
		}
		if trimmed == name {
			// The bare "<BenchmarkName>" line go test emits before the
			// benchmark output — it is also predictable noise.
			continue
		}
		return trimmed
	}
	return ""
}

func (t *testEventHandler) outputInProgress(value string) {
	inProgressVisibleLen := utf8.RuneCountInString(ansi.Strip(value))
	defer func() {
		t.lastInProgressVisibleLen = inProgressVisibleLen
	}()

	// Clear the previous progress line, then write the new one.
	t.inProgressBuf = t.inProgressBuf[:0]
	t.inProgressBuf = append(t.inProgressBuf, '\r')
	t.inProgressBuf = slices.Grow(t.inProgressBuf, 1+t.lastInProgressVisibleLen)
	t.inProgressBuf = t.inProgressBuf[:1+t.lastInProgressVisibleLen]

	buf := t.inProgressBuf[1:]
	if len(buf) > 0 {
		buf[0] = ' '
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}

	t.inProgressBuf = append(t.inProgressBuf, '\r')
	t.inProgressBuf = append(t.inProgressBuf, value...)

	_, _ = os.Stdout.Write(t.inProgressBuf)
}

var nl = []byte("\n")
