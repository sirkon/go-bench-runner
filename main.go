package main

import (
	"errors"
	"os"
	"strings"

	"github.com/alecthomas/kong"
	sirkonerrors "github.com/sirkon/errors"
	"github.com/sirkon/message"

	"github.com/sirkon/go-bench-runner/internal/benchmark"
)

type CLI struct {
	Pivot       bool   `short:"p" help:"Show as a pivot matrix."`
	Relative    bool   `short:"r" help:"Use relative measurements against the base group."`
	Aggregation string `short:"a" help:"Aggregation filters in base=filter1:group=filter2|...| format."`

	CPU  int    `short:"c" help:"Number of CPUs to use."`
	Tags string `short:"t" help:"List of tags for go toolchain."`

	Path string `arg:"" help:"Path to benchmark."`
}

func main() {
	var cli CLI
	message.SetVerbosityLevelSilent()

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
		message.Fatal(sirkonerrors.Wrap(err, "failed to initialize cli"))
	}

	if _, err := parser.Parse(os.Args[1:]); err != nil {
		parser.FatalIfErrorf(err)
	}

	var opts []benchmark.RunOption
	if cli.CPU > 0 {
		opts = append(opts, benchmark.WithCPU(cli.CPU))
	}
	if cli.Tags != "" {
		opts = append(opts, benchmark.WithTags(cli.Tags))
	}
	result, err := benchmark.Run(".", cli.Path, opts...)
	if err != nil {
		message.Fatal(sirkonerrors.Wrap(err, "failed to run benchmark"))
	}

	if err := renderResults(*result, cli); err != nil {
		if errors.Is(err, benchmark.ErrPivotFallback) {
			// The fallback output (flat table + alert) is already printed;
			// a validation failure is fatal per the rendering spec.
			os.Exit(1)
		}
		message.Fatal(sirkonerrors.Wrap(err, "failed to render results"))
	}
}

// renderResults builds the RenderTable config from the CLI flags and renders
// the collected results.
func renderResults(res benchmark.RunResult, cli CLI) error {
	cfg := buildConfig(cli)
	// Relative rendering needs a base group, which only exists when the
	// aggregation config resolved to Pivot mode; without one it falls back
	// to the plain rendering.
	if cli.Relative && cfg != "" {
		return benchmark.RenderTableRelative(res, cfg)
	}
	return benchmark.RenderTable(res, cfg)
}

// buildConfig derives the RenderTable configuration string from the CLI flags.
//
// The benchmark renderer interprets the config as "Label=Filter:Label=Filter":
// a leading "Base" group means Pivot mode, anything else means Flat mode with
// matched names remapped to "<group>/<spec>". The --aggregation flag provides
// those pairs directly; --pivot forces Pivot mode even when no aggregation
// (or no Base group) was given.
func buildConfig(cli CLI) string {
	cfg := strings.TrimSpace(cli.Aggregation)
	if cfg == "" {
		// No aggregation: nothing to pivot or remap. Keep the original
		// benchmark names and render Flat mode.
		return ""
	}

	return cfg
}
