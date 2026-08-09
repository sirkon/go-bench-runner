package integration

import (
	"testing"
	"time"
)

func BenchmarkHappy(b *testing.B) {
	b.Run("run-1", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			time.Sleep(time.Millisecond)
		}
	})

	b.Run("run-2", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			time.Sleep(time.Millisecond * 10)
		}
	})

	b.Run("run-3", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			time.Sleep(time.Millisecond * 100)
		}
	})
}


