package benchmark

import (
	"os/exec"
	"time"

	"github.com/sirkon/errors"
)

func Run(filter string, path string, opts ...RunOption) (*RunResult, error) {
	cmdOptions := []string{"test", "-run", "^$", "-bench", filter, "-json", "."}
	for _, opt := range opts {
		cmdOptions = opt(specialHiddenType{}, cmdOptions)
	}
	cmd := exec.Command("go", cmdOptions...)
	if path != "" && path != "." {
		cmd.Dir = path
	}

	handler := &testEventHandler{result: RunResult{Package: path}}
	cmd.Stdout = handler
	runErr := cmd.Run()

	// The failure output of individual benchmarks is known from the JSON
	// stream; surface it even when the underlying go test process itself
	// failed to start or exited abnormally.
	if err := handler.failure(); err != nil {
		return nil, errors.Wrap(err, "final process of the benchmark output")
	}

	if runErr != nil {
		// A non-zero exit without per-benchmark fail events means a build
		// failure, which is only visible on stderr.
		return nil, errors.Wrap(runErr, "run go test facility")
	}

	return &handler.result, nil
}

// RunResult represents benchmark run.
type RunResult struct {
	OS      string
	Arch    string
	Package string
	CPU     string

	Results []Result
}

// Result represents single benchmark measurements.
type Result struct {
	Name        string
	Iterations  int
	NsPerOp     time.Duration
	BytesPerOp  int64
	AllocsPerOp int
	HasMem      bool
	HasAllocs   bool
}
