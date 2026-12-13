package timeline

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// ParseTimecode parses seconds, MM:SS[.fraction], or HH:MM:SS[.fraction].
// Fractional seconds support up to nanosecond precision; no floating-point
// conversion is used.
func ParseTimecode(input string) (Time, error) {
	value := strings.TrimSpace(input)
	if value == "" { return 0, errors.New("timecode is empty") }
	parts := strings.Split(value, ":")
	if len(parts) < 1 || len(parts) > 3 { return 0, errors.New("timecode must be SS, MM:SS, or HH:MM:SS") }
	secondsPart := parts[len(parts)-1]
	whole, fraction, hasFraction := strings.Cut(secondsPart, ".")
	if hasFraction && (fraction == "" || len(fraction) > 9) {
		return 0, errors.New("fractional seconds must contain 1 to 9 digits")
	}
	seconds, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || seconds < 0 { return 0, errors.New("invalid seconds field") }
	var hours, minutes int64
	if len(parts) == 2 {
		minutes, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil || minutes < 0 { return 0, errors.New("invalid minutes field") }
	} else if len(parts) == 3 {
		hours, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil || hours < 0 { return 0, errors.New("invalid hours field") }
		minutes, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil || minutes < 0 || minutes >= 60 { return 0, errors.New("minutes must be between 0 and 59") }
	}
	if len(parts) > 1 && seconds >= 60 { return 0, errors.New("seconds must be between 0 and 59 when minutes or hours are present") }
	nanos := int64(0)
	if hasFraction {
		padded := fraction + strings.Repeat("0", 9-len(fraction))
		nanos, err = strconv.ParseInt(padded, 10, 64)
		if err != nil { return 0, errors.New("invalid fractional seconds") }
	}
	totalSeconds := big.NewInt(hours)
	totalSeconds.Mul(totalSeconds, big.NewInt(3600))
	minuteSeconds := new(big.Int).Mul(big.NewInt(minutes), big.NewInt(60))
	minuteSeconds.Add(minuteSeconds, big.NewInt(seconds))
	totalSeconds.Add(totalSeconds, minuteSeconds)
	totalNanos := new(big.Int).Mul(totalSeconds, big.NewInt(int64(Second)))
	totalNanos.Add(totalNanos, big.NewInt(nanos))
	if !totalNanos.IsInt64() || totalNanos.Sign() < 0 {
		return 0, errors.New("timecode overflows timeline time")
	}
	return Time(totalNanos.Int64()), nil
}

// FormatTimecode formats a non-negative time using HH:MM:SS and a trimmed
// fractional component with up to nine digits, preserving nanosecond precision.
func FormatTimecode(value Time) string {
	if value < 0 { return "—" }
	whole := int64(value / Second)
	fraction := int64(value % Second)
	hours := whole / 3600
	minutes := (whole / 60) % 60
	seconds := whole % 60
	base := fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	if fraction == 0 { return base }
	fractionText := fmt.Sprintf("%09d", fraction)
	fractionText = strings.TrimRight(fractionText, "0")
	return base + "." + fractionText
}
