package main

import (
	"github.com/sirkon/message"

	"github.com/sirkon/go-bench-runner/internal/benchmark"
)

type CommandHappyAndFailCombined struct{}

func (CommandHappyAndFailCombined) Run(ctx *RunContext) error {
	_, err := benchmark.Run(".", "./internal/integration")
	if err != nil {
		message.Errorf("benchmarks failed: %s", err)
	}

	return nil
}
