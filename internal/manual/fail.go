package main

import (
	"github.com/sirkon/errors"
	"github.com/sirkon/message"

	"github.com/sirkon/go-bench-runner/internal/benchmark"
)

type CommandFail struct{}

func (CommandFail) Run(ctx *RunContext) error {
	_, err := benchmark.Run("^BenchmarkFail$", "./internal/integration")
	if err == nil {
		return errors.New("successful run of benchmark when it was expected to fail")
	}

	message.Infof("expected run benchmark failure with %s", err.Error())
	return nil
}
