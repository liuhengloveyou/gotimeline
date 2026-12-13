package mygo

import (
	"testing"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func TestTickStep(t *testing.T) {
	tests := []struct {
		name string
		scale float64
		want timeline.Time
	}{
		{name: "dense", scale: 100, want: timeline.Second},
		{name: "medium", scale: 20, want: 5 * timeline.Second},
		{name: "sparse", scale: 0.01, want: 600 * timeline.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tickStep(tt.scale); got != tt.want {
				t.Fatalf("tickStep(%v) = %v, want %v", tt.scale, got, tt.want)
			}
		})
	}
}

func TestFormatTime(t *testing.T) {
	tests := []struct {
		input timeline.Time
		want string
	}{
		{input: 0, want: "00:00"},
		{input: 59 * timeline.Second, want: "00:59"},
		{input: 60 * timeline.Second, want: "01:00"},
		{input: 61*timeline.Second + 900*timeline.Millisecond, want: "01:01"},
		{input: -timeline.Second, want: "00:00"},
	}
	for _, tt := range tests {
		if got := formatTime(tt.input); got != tt.want {
			t.Errorf("formatTime(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
