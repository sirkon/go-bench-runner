package main

import (
	"testing"
	"time"
)

func BenchmarkMatrixBase(b *testing.B) {
	b.Run("short", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = time.Now().UnixNano()
		}
	})
	b.Run("mid", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			time.Sleep(time.Millisecond)
		}
	})
	b.Run("long", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			time.Sleep(time.Millisecond * 10)
		}
	})
}

func BenchmarkMatrixOther(b *testing.B) {
	b.Run("short", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = time.Now().UnixNano() + 1
		}
	})
	b.Run("mid", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			time.Sleep(time.Millisecond)
		}
	})
	b.Run("long", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			time.Sleep(time.Millisecond * 20)
		}
	})
}
