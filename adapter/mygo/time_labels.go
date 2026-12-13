package mygo

import (
	"fmt"

	"github.com/liuhengloveyou/gotimeline/timeline"
)

func tickStep(pixelsPerSecond float64) timeline.Time {
	for _, seconds := range []int64{1, 2, 5, 10, 15, 30, 60, 120, 300, 600} {
		if float64(seconds)*pixelsPerSecond >= 64 {
			return timeline.Time(seconds) * timeline.Second
		}
	}
	return 600 * timeline.Second
}

func formatTime(t timeline.Time) string {
	if t < 0 { t = 0 }
	total := int64(t / timeline.Second)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}


