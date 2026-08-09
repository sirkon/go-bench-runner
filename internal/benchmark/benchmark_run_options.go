package benchmark

import (
	"strconv"
)

type specialHiddenType struct{}

type RunOption func(_ specialHiddenType, opts []string) []string

func WithCPU(n int) RunOption {
	return func(_ specialHiddenType, opts []string) []string {
		return append(opts, "-cpu", strconv.Itoa(n))
	}
}

func WithTags(t string) RunOption {
	return func(_ specialHiddenType, opts []string) []string {
		return append(opts, "-tags", t)
	}
}
