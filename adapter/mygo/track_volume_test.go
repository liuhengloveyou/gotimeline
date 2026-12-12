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

func TestTrackPanFromX(t *testing.T) {
	tests := []struct { name string; x, want float64 }{
		{name:"left", x:8, want:-1},
		{name:"center", x:34, want:0},
		{name:"right", x:60, want:1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got:=trackPanFromX(tc.x,8,52); got!=tc.want { t.Fatalf("trackPanFromX()=%v want %v",got,tc.want) }
		})
	}
}
