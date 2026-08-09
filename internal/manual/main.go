package main

import (
	"os"

	"github.com/alecthomas/kong"
	"github.com/sirkon/errors"
	"github.com/sirkon/message"
)

type CLI struct {
	Happy CommandHappy `cmd:"" help:"Run and check results of successful BenchmarkHappy." default:"1"`
	Fail  CommandFail  `cmd:"" help:"Check if BenchmarkFail actually fails."`

	Combined CommandHappyAndFailCombined `cmd:"" help:"Run all integration tests and expect an error."`
}

type RunContext struct{}

func main() {
	var cli CLI

	parser, err := kong.New(
		&cli,
		kong.Name("A set of scenarios for manual testing."),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Summary: true,
			Compact: true,
		}),
	)
	if err != nil {
		message.Fatal(errors.Wrap(err, "failed to initialize cli"))
	}

	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		parser.FatalIfErrorf(err)
	}

	runCtx := &RunContext{}
	if err := ctx.Run(runCtx); err != nil {
		message.Error(errors.Wrap(err, "execution failed"))
	}
}
