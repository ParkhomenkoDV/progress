package progress

import (
	"testing"
	"time"
)

func BenchmarkAdd(b *testing.B) {
	bar := &Bar{}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			bar.Add(1)
		}
	})
}

func BenchmarkAddError(b *testing.B) {
	bar := &Bar{}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			bar.AddError(1)
		}
	})
}

func BenchmarkGetLoad(b *testing.B) {
	bar := &Bar{length: 50, total: 1_000}
	done := uint64(750)
	for b.Loop() {
		bar.getLoad(done)
	}
}

// BenchmarkFormatDuration замеряет производительность форматирования.
func BenchmarkFormatDuration(b *testing.B) {
	durations := []time.Duration{
		0,
		5 * time.Second,
		2*time.Minute + 30*time.Second,
		1*time.Hour + 20*time.Minute + 15*time.Second,
		100 * time.Hour,
		-2*time.Hour - 30*time.Minute,
	}

	b.ResetTimer()
	for b.Loop() {
		for _, d := range durations {
			formatDuration(d)
		}
	}
}
