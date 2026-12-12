package mygo

import "testing"

func TestTrackVolumeFromX(t *testing.T) {
	tests := []struct {
		name string
		x float64
		want float64
	}{
		{name: "minimum", x: -20, want: 0},
		{name: "unity", x: 52, want: 1},
		{name: "maximum", x: 200, want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := trackVolumeFromX(tc.x, 8, 88); got != tc.want {
				t.Fatalf("trackVolumeFromX() = %v, want %v", got, tc.want)
			}
		})
	}
}
