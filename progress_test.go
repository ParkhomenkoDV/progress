package progress

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	interval := 500 * time.Millisecond
	desc := "test"
	length := uint8(20)
	total := uint64(100)
	bar := New(interval, desc, length, total, true, true, false)

	if bar.interval != interval {
		t.Errorf("Interval = %v, want %v", bar.interval, interval)
	}
	if bar.description != desc {
		t.Errorf("Description = %q, want %q", bar.description, desc)
	}
	if bar.length != length {
		t.Errorf("Length = %d, want %d", bar.length, length)
	}
	if bar.total != total {
		t.Errorf("Total = %d, want %d", bar.total, total)
	}
	if bar.done.Load() != 0 {
		t.Errorf("done = %d, want 0", bar.done.Load())
	}
	if bar.errs.Load() != 0 {
		t.Errorf("errs = %d, want 0", bar.errs.Load())
	}
	if !bar.showETA || !bar.showSpeed || bar.leave {
		t.Errorf("ShowETA=%v, ShowSpeed=%v, Leave=%v, want true, true, false", bar.showETA, bar.showSpeed, bar.leave)
	}
}

func TestAddAndAddError(t *testing.T) {
	bar := New(time.Second, "", 0, 0, false, false, false)
	bar.Add(5)
	if bar.done.Load() != 5 {
		t.Errorf("done = %d, want 5", bar.done.Load())
	}
	bar.AddError(3)
	if bar.errs.Load() != 3 {
		t.Errorf("errs = %d, want 3", bar.errs.Load())
	}
}

func TestGetLoad(t *testing.T) {
	tests := []struct {
		want string
		done uint64
	}{
		{"|          |", 0},
		{"|-----     |", 50},
		{"|----------|", 100},
		{"|---       |", 33},
	}
	for _, tt := range tests {
		bar := &Bar{length: 10, total: 100}
		got := bar.getLoad(tt.done)
		if got != tt.want {
			t.Errorf("getLoad(%v) = %q, want %q", tt.done, got, tt.want)
		}
	}

	t.Run("шкала отключена", func(t *testing.T) {
		bar := &Bar{total: 100}
		if s := bar.getLoad(50); s != "" {
			t.Errorf("getLoad with Length=0 = %q, want empty", s)
		}
	})

	t.Run("план неизвестен", func(t *testing.T) {
		bar := Bar{length: 10}
		if s := bar.getLoad(50); s != "" {
			t.Errorf("getLoad with Total=0 = %q, want empty", s)
		}
	})
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name string
		want string
		dur  time.Duration
	}{
		{"нулевая", "0h0m0s", 0},
		{"только секунды", "0h0m5s", 5 * time.Second},
		{"только минуты", "0h2m0s", 2 * time.Minute},
		{"только часы", "3h0m0s", 3 * time.Hour},
		{"часы+минуты", "2h30m0s", 2*time.Hour + 30*time.Minute},
		{"часы+минуты+секунды", "1h20m15s", 1*time.Hour + 20*time.Minute + 15*time.Second},
		{"округление вверх", "1h20m16s", 1*time.Hour + 20*time.Minute + 15*time.Second + 500*time.Millisecond},
		{"округление вниз", "1h20m15s", 1*time.Hour + 20*time.Minute + 15*time.Second + 200*time.Millisecond},
		{"большая длительность", "100h0m0s", 100 * time.Hour},
		{"отрицательная (только часы)", "-1h0m0s", -1 * time.Hour},
		{"отрицательная (часы+минуты)", "-2h30m0s", -2*time.Hour - 30*time.Minute},
		{"отрицательная с секундами", "-1h2m3s", -1*time.Hour - 2*time.Minute - 3*time.Second},
		{"отрицательная с округлением", "-1h2m4s", -1*time.Hour - 2*time.Minute - 3*time.Second - 600*time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDuration(tt.dur)
			if got != tt.want {
				t.Errorf("formatDuration(%v) = %q, want %q", tt.dur, got, tt.want)
			}
		})
	}
}
