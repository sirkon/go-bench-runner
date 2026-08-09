package main

import (
	"fmt"

	"github.com/sirkon/errors"

	"github.com/sirkon/go-bench-runner/internal/benchmark"
)

type CommandHappy struct{}

// Run runs BenchmarkHappy from internal/integration and collects data
func (*CommandHappy) Run(ctx *RunContext) error {
	result, err := benchmark.Run("^BenchmarkHappy$", "./internal/integration")
	if err != nil {
		return errors.Wrap(err, "run benchmark")
	}

	if len(result.Results) != 3 {
		return errors.Newf("expected results for 3 tests, got %d", len(result.Results))
	}

	if err := checkIterationsDecrease(result.Results); err != nil {
		return err
	}

	if err := checkSlowingDown(result.Results); err != nil {
		return err
	}

	return nil
}

// checkIterationsDecrease verifies each consecutive benchmark performs fewer
// iterations than the previous one.
func checkIterationsDecrease(results []benchmark.Result) error {
	for i := 1; i < len(results); i++ {
		if results[i].Iterations >= results[i-1].Iterations {
			fmt.Printf("iterations did not decrease: %s (%d) -> %s (%d)\n",
				results[i-1].Name, results[i-1].Iterations,
				results[i].Name, results[i].Iterations)

			unreliablityNote()
			return fmt.Errorf("iteration count check failed")
		}
	}
	return nil
}

func unreliablityNote() {
	fmt.Println(
		"*These results are not 100% reliable and you may want to rerun,\n" +
			"because the slowness could be caused by 3rd party apps taking CPU\n" +
			"time during some of the runs.*",
	)
}

// checkSlowingDown verifies each benchmark takes more time per operation than
// the previous one.
func checkSlowingDown(results []benchmark.Result) error {
	for i := 1; i < len(results); i++ {
		prev := results[i-1].NsPerOp
		curr := results[i].NsPerOp

		if curr <= prev {
			fmt.Printf("benchmark is not slower: %s (%s) -> %s (%s)\n",
				results[i-1].Name, prev,
				results[i].Name, curr)
			fmt.Println("*These results are not 100% reliable, a user may want to rerun,\nbecause the slowness could be caused by 3rd party apps taking CPU\ntime during some of the runs.*")
			return fmt.Errorf("slowing down check failed")
		}
	}
	return nil
}
