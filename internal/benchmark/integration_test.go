//go:build integration

package benchmark

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRealBenchmark(t *testing.T) {
	res, err := Run("^BenchmarkHappy", "../integration")
	if err != nil {
		t.Fatalf("failed to run benchmark: %v", err)
	}

	assert.Len(t, res.Results, 3, "should have 3 results")
}
