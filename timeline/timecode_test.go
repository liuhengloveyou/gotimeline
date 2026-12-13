package timeline

import "testing"

func TestParseAndFormatTimecodePreservesNanoseconds(t *testing.T) {
	for _, tc := range []struct{ input string; want Time }{
		{"1", Second},
		{"01:02", 62*Second},
		{"01:02:03.125", (3723*Second)+(125*Millisecond)},
		{"01:02:03.123456789", Time(3723*int64(Second)+123456789)},
		{"0:00:00.000000001", Nanosecond},
	} {
		got, err := ParseTimecode(tc.input)
		if err != nil { t.Fatalf("ParseTimecode(%q): %v", tc.input, err) }
		if got != tc.want { t.Fatalf("ParseTimecode(%q) = %d, want %d", tc.input, got, tc.want) }
		if roundTrip, err := ParseTimecode(FormatTimecode(got)); err != nil || roundTrip != got {
			t.Fatalf("round trip %q => %d, %v; want %d", tc.input, roundTrip, err, got)
		}
	}
}

func TestParseTimecodeRejectsInvalidAndOverflow(t *testing.T) {
	for _, input := range []string{"", "-1", "1:60", "1:2:60", "1.1234567890", "1.", "1:2:3:4", "999999999999999999999:00:00", "9223372036854775807:00"} {
		if _, err := ParseTimecode(input); err == nil { t.Fatalf("ParseTimecode(%q) should fail", input) }
	}
}

func TestFormatTimecodeNegative(t *testing.T) {
	if got := FormatTimecode(-1); got != "—" { t.Fatalf("FormatTimecode(-1) = %q", got) }
}
