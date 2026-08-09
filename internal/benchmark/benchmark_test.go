package benchmark

import (
	"strings"
	"testing"
)

func TestEventParsing(t *testing.T) {
	stream := strings.Join([]string{
		`{"Time":"2026-08-09T04:07:43.124483977+03:00","Action":"start","Package":"benchprobe"}`,
		`{"Time":"2026-08-09T04:07:43.126485418+03:00","Action":"output","Package":"benchprobe","Output":"goos: linux\n"}`,
		`{"Time":"2026-08-09T04:07:43.126495985+03:00","Action":"output","Package":"benchprobe","Output":"goarch: amd64\n"}`,
		`{"Time":"2026-08-09T04:07:43.126498373+03:00","Action":"output","Package":"benchprobe","Output":"pkg: benchprobe\n"}`,
		`{"Time":"2026-08-09T04:07:43.126500204+03:00","Action":"output","Package":"benchprobe","Output":"cpu: 12th Gen Intel(R) Core(TM) i7-12700K\n"}`,
		`{"Time":"2026-08-09T04:07:43.126502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkFib"}`,
		`{"Time":"2026-08-09T04:07:44.514452808+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkFib","Output":"BenchmarkFib-20    \t 6635503\t       181.4 ns/op\t       0 B/op\t       0 allocs/op\n"}`,
		`{"Time":"2026-08-09T04:07:45.911441813+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkSub/tiny"}`,
		`{"Time":"2026-08-09T04:07:46.911441813+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkSub/tiny","Output":"BenchmarkSub/tiny-20         \t840598449\t         1.488 ns/op\t       0 B/op\t       0 allocs/op\n"}`,
		`{"Time":"2026-08-09T04:07:47.285279284+03:00","Action":"pass","Package":"benchprobe","Elapsed":4.161}`,
	}, "\n") + "\n"

	var h testEventHandler
	if _, err := h.Write([]byte(stream)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	res := h.result
	if res.OS != "linux" || res.Arch != "amd64" || res.CPU == "" || res.Package != "benchprobe" {
		t.Errorf("header mismatch: %+v", res)
	}
	if len(res.Results) != 2 {
		t.Fatalf("want 2 results, got %d", len(res.Results))
	}

	fib := res.Results[0]
	if fib.Name != "BenchmarkFib" || fib.Iterations != 6635503 {
		t.Errorf("fib mismatch: %+v", fib)
	}
	if !fib.HasMem || fib.BytesPerOp != 0 || !fib.HasAllocs || fib.AllocsPerOp != 0 {
		t.Errorf("mem fields mismatch: %+v", fib)
	}

	sub := res.Results[1]
	if sub.Name != "BenchmarkSub/tiny" {
		t.Errorf("subname mismatch: %q", sub.Name)
	}
}

func TestEventParsingNoMem(t *testing.T) {
	stream := strings.Join([]string{
		`{"Time":"2026-08-09T04:07:43.124483977+03:00","Action":"start","Package":"benchprobe"}`,
		`{"Time":"2026-08-09T04:07:43.126502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkFib"}`,
		`{"Time":"2026-08-09T04:07:44.514452808+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkFib","Output":"BenchmarkFib-20    \t 6635503\t       181.4 ns/op\n"}`,
		`{"Time":"2026-08-09T04:07:47.285279284+03:00","Action":"pass","Package":"benchprobe","Elapsed":4.161}`,
	}, "\n") + "\n"

	var h testEventHandler
	if _, err := h.Write([]byte(stream)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	fib := h.result.Results[0]
	if fib.HasMem || fib.HasAllocs {
		t.Errorf("expected no mem flags, got %+v", fib)
	}
}

func TestEventParsingNumericSubName(t *testing.T) {
	stream := strings.Join([]string{
		`{"Time":"2026-08-09T04:07:43.124483977+03:00","Action":"start","Package":"benchprobe"}`,
		`{"Time":"2026-08-09T04:07:43.126502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkSub/2024"}`,
		`{"Time":"2026-08-09T04:07:44.514452808+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkSub/2024","Output":"BenchmarkSub/2024-20 \t 6635503\t       181.4 ns/op\n"}`,
		`{"Time":"2026-08-09T04:07:47.285279284+03:00","Action":"pass","Package":"benchprobe","Elapsed":4.161}`,
	}, "\n") + "\n"

	var h testEventHandler
	if _, err := h.Write([]byte(stream)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if got := h.result.Results[0].Name; got != "BenchmarkSub/2024" {
		t.Errorf("name mismatch: %q", got)
	}
}

func TestEventParsingFailure(t *testing.T) {
	stream := strings.Join([]string{
		`{"Time":"2026-08-09T04:07:43.124483977+03:00","Action":"start","Package":"benchprobe"}`,
		`{"Time":"2026-08-09T04:07:43.126502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkFail"}`,
		`{"Time":"2026-08-09T04:07:43.126928735+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkFail","Output":"    fail_test.go:11: benchmark XXX failed\n"}`,
		`{"Time":"2026-08-09T04:07:43.126954549+03:00","Action":"fail","Package":"benchprobe","Test":"BenchmarkFail"}`,
	}, "\n") + "\n"

	var h testEventHandler
	if _, err := h.Write([]byte(stream)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	err := h.failure()
	if err == nil {
		t.Fatal("expected failure error")
	}
	if !strings.Contains(err.Error(), "benchmark XXX failed") {
		t.Errorf("want failure text in error, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "benchmark BenchmarkFail failed") {
		t.Errorf("want benchmark name in error, got %q", err.Error())
	}
}

func TestEventParsingMultipleFailures(t *testing.T) {
	stream := strings.Join([]string{
		`{"Time":"2026-08-09T04:07:43.124483977+03:00","Action":"start","Package":"benchprobe"}`,
		`{"Time":"2026-08-09T04:07:43.126502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkA"}`,
		`{"Time":"2026-08-09T04:07:43.126928735+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkA","Output":"    a_test.go:11: A exploded\n"}`,
		`{"Time":"2026-08-09T04:07:43.126954549+03:00","Action":"fail","Package":"benchprobe","Test":"BenchmarkA"}`,
		`{"Time":"2026-08-09T04:07:43.226502738+03:00","Action":"run","Package":"benchprobe","Test":"BenchmarkB"}`,
		`{"Time":"2026-08-09T04:07:43.226928735+03:00","Action":"output","Package":"benchprobe","Test":"BenchmarkB","Output":"    b_test.go:11: B exploded\n"}`,
		`{"Time":"2026-08-09T04:07:43.226954549+03:00","Action":"fail","Package":"benchprobe","Test":"BenchmarkB"}`,
	}, "\n") + "\n"

	var h testEventHandler
	if _, err := h.Write([]byte(stream)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	err := h.failure()
	if err == nil {
		t.Fatal("expected failure error")
	}
	if !strings.Contains(err.Error(), "2 benchmarks failed") {
		t.Errorf("want plural failure count, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "BenchmarkA: a_test.go:11: A exploded") {
		t.Errorf("want BenchmarkA message, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "BenchmarkB: b_test.go:11: B exploded") {
		t.Errorf("want BenchmarkB message, got %q", err.Error())
	}
}
