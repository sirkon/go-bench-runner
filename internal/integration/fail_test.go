package integration

import (
	"testing"
)

const FailTestErrorText = "benchmark XXX failed"

func BenchmarkFail(b *testing.B) {
	b.Run("1", func(b *testing.B) {
		b.Fatal(FailTestErrorText)
	})

	b.Run("2", func(b *testing.B) {
		b.Fatal(FailTestErrorText)
	})
}
