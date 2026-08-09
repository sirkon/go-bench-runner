package benchmark

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func sampleRunResult() RunResult {
	return RunResult{
		OS:      "linux",
		Arch:    "amd64",
		Package: "benchprobe",
		CPU:     "12th Gen Intel(R) Core(TM) i7-12700K",
		Results: []Result{
			{Name: "BenchmarkSort/2", Iterations: 1000, NsPerOp: 100 * time.Nanosecond, BytesPerOp: 8, AllocsPerOp: 1, HasMem: true, HasAllocs: true},
			{Name: "BenchmarkSize/2", Iterations: 2000, NsPerOp: 50 * time.Nanosecond, BytesPerOp: 4, AllocsPerOp: 0, HasMem: true, HasAllocs: true},
			{Name: "BenchmarkSort/4", Iterations: 500, NsPerOp: 300 * time.Nanosecond, BytesPerOp: 16, AllocsPerOp: 2, HasMem: true, HasAllocs: true},
			{Name: "BenchmarkSize/4", Iterations: 1000, NsPerOp: 120 * time.Nanosecond, BytesPerOp: 8, AllocsPerOp: 1, HasMem: true, HasAllocs: true},
		},
	}
}

// render captures the table output for a config into a string.
func render(res RunResult, cfg string) (string, error) {
	return renderWith(res, cfg, false)
}

// renderRelative captures the relative-mode table output for a config.
func renderRelative(res RunResult, cfg string) (string, error) {
	return renderWith(res, cfg, true)
}

// renderWith captures the table output for a config and mode into a string.
func renderWith(res RunResult, cfg string, relative bool) (string, error) {
	var sb strings.Builder
	err := renderTableTo(&sb, res, cfg, relative)
	return sb.String(), err
}

func TestRenderFlatNoConfig(t *testing.T) {
	out, err := render(sampleRunResult(), "")
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	for _, want := range []string{"BenchmarkSort/2", "BenchmarkSort/4", "BenchmarkSize/2", "BenchmarkSize/4"} {
		if !strings.Contains(out, want) {
			t.Errorf("flat output missing %q:\n%s", want, out)
		}
	}
	for _, want := range []string{"os", "arch", "cpu", "package", "Iters", "Ns/Op"} {
		if !strings.Contains(out, want) {
			t.Errorf("flat output missing header %q:\n%s", want, out)
		}
	}
}

func TestRenderPivotExcludesUnmatched(t *testing.T) {
	// A config with Base goes to Pivot mode; unmatched records are excluded.
	res := sampleRunResult()
	res.Results = append(res.Results, Result{Name: "BenchmarkUnmatched/9", Iterations: 1, NsPerOp: 10})
	cfg := "Base=BenchmarkSort:Another=BenchmarkSize"
	out, err := render(res, cfg)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	if strings.Contains(out, "BenchmarkUnmatched/9") {
		t.Errorf("pivot output must exclude unmatched, got:\n%s", out)
	}
	for _, want := range []string{"C:", "Base", "Another"} {
		if !strings.Contains(out, want) {
			t.Errorf("pivot output missing %q:\n%s", want, out)
		}
	}
}

func TestParseConfig(t *testing.T) {
	rc, err := parseConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if rc.mode != flatMode || len(rc.filters) != 0 {
		t.Errorf("empty config: want flat/0, got %v/%d", rc.mode, len(rc.filters))
	}

	rc, err = parseConfig("Base=BenchmarkSort:Other=BenchmarkSize")
	if err != nil {
		t.Fatal(err)
	}
	if rc.mode != pivotMode || len(rc.filters) != 2 {
		t.Errorf("pivot config: want pivot/2, got %v/%d", rc.mode, len(rc.filters))
	}
	if rc.filters[0].label != "Base" {
		t.Errorf("first filter must be Base, got %q", rc.filters[0].label)
	}
}

func TestMatchFilter(t *testing.T) {
	rc, err := parseConfig("Base=BenchmarkSort:Other=BenchmarkSize")
	if err != nil {
		t.Fatal(err)
	}

	g, s, ok := matchFilter("BenchmarkSort/2", rc.filters)
	if !ok || g != "Base" || s != "2" {
		t.Errorf("match BenchmarkSort/2: got %q/%q/%v", g, s, ok)
	}
	g, s, ok = matchFilter("BenchmarkSize/4", rc.filters)
	if !ok || g != "Other" || s != "4" {
		t.Errorf("match BenchmarkSize/4: got %q/%q/%v", g, s, ok)
	}
	if _, _, ok = matchFilter("BenchmarkOther/9", rc.filters); ok {
		t.Error("should not match BenchmarkOther/9")
	}
}

func TestPivotRendering(t *testing.T) {
	cfg := "Base=BenchmarkSort:Other=BenchmarkSize"
	out, err := render(sampleRunResult(), cfg)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	for _, want := range []string{"C:", "Base", "Other"} {
		if !strings.Contains(out, want) {
			t.Errorf("pivot output missing %q:\n%s", want, out)
		}
	}
}

func TestPivotRelativeRendering(t *testing.T) {
	cfg := "Base=BenchmarkSort:Other=BenchmarkSize"
	out, err := renderRelative(sampleRunResult(), cfg)
	if err != nil {
		t.Fatalf("render: %v", err)
	}

	// Base column is the baseline (1.00); the Other column reports the
	// NsPerOp ratio against the base group value for the same spec
	// (50/100 and 120/300).
	for _, want := range []string{"1.00", "0.50", "0.40"} {
		if !strings.Contains(out, want) {
			t.Errorf("relative output missing %q:\n%s", want, out)
		}
	}
	// No absolute markers or memory metrics in relative mode.
	if strings.Contains(out, "C:") || strings.Contains(out, "M:") || strings.Contains(out, "A:") {
		t.Errorf("relative output must not carry markers:\n%s", out)
	}
}

func TestRenderRelativeNoPivotFallsBack(t *testing.T) {
	abs, err := render(sampleRunResult(), "")
	if err != nil {
		t.Fatal(err)
	}
	rel, err := renderRelative(sampleRunResult(), "")
	if err != nil {
		t.Fatal(err)
	}
	if abs != rel {
		t.Errorf("relative without a base group must match plain Flat output")
	}
}

func TestPivotOverlapFallback(t *testing.T) {
	// Two records in the same group "BenchmarkSort" both yield the "2" spec.
	res := RunResult{
		OS:      "linux",
		Arch:    "amd64",
		Package: "p",
		CPU:     "cpu",
		Results: []Result{
			{Name: "BenchmarkSort/2", Iterations: 1, NsPerOp: 10},
			{Name: "BenchmarkSort/2", Iterations: 2, NsPerOp: 20},
		},
	}
	cfg := "Base=BenchmarkSort"

	out, err := render(res, cfg)
	if !errors.Is(err, ErrPivotFallback) {
		t.Errorf("expected ErrPivotFallback, got %v", err)
	}
	if !strings.Contains(out, "Pivot mode validation failed") {
		t.Errorf("expected fallback alert, got %q", out)
	}
}
