package main

import (
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.Local)

func TestParseSinceValues(t *testing.T) {
	tests := []struct {
		name string
		input string
		want time.Time
		wantErr bool
	} {
		{"days", "5d", testNow.AddDate(0, 0, -5), false},
		{"hours", "2h", testNow.Add(-2 * time.Hour), false},
		{"minute", "90m", testNow.Add(-90 * time.Minute), false},
		{"extra spaces", "  5d ", testNow.AddDate(0, 0, -5), false},
		{"zero days", "0d", time.Time{}, true},
		{"negative days", "-5d", time.Time{}, true},
		{"negative hours", "-5h", time.Time{}, true},
		{"negative minutes", "-5m", time.Time{}, true},
		{"unsupported unit", "8bi", time.Time{}, true},
		{"empty value", "", time.Time{}, true},
		{"future date", "2029-01-01", time.Time{}, true},
		{"impossible date", "2026-01-80", time.Time{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := parseSinceValues(tt.input, testNow)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSince(%q) error = %v, want error %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && !res.Equal(tt.want) {
				t.Errorf("parseSince(%q) = %v, want error %v", tt.input, res, tt.wantErr)
			}
		})
	}
}

func TestParseBrowseFlagsSince(t *testing.T) {
	// --since value not provided
	flags, err := parseBrowseFlags([]string{}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !flags.Since.IsZero() {
		t.Errorf("expected no --since filter, got %v", flags.Since)
	}

	// valid --since value provided
	flags, err = parseBrowseFlags([]string{"--since=5d"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if want := testNow.AddDate(0, 0, -5); !flags.Since.Equal(want) {
		t.Errorf("Since = %v, want %v", flags.Since, want)
	}
	if flags.SinceLabel != "5d" {
		t.Errorf("SinceLabel = %s, want %s", flags.SinceLabel, "5d")
	}

	// invalid --since value provided
	if _, err := parseBrowseFlags([]string{"--since=5w"}, testNow); err == nil {
		t.Error("expected an error for invalid --since=5w")
	}
} 

func TestParseBrowseFlagsUntil(t *testing.T) {
	// --until value not provided
	flags, err := parseBrowseFlags([]string{}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if !flags.Until.IsZero() {
		t.Errorf("expected no --until filter, got %v", flags.Until)
	}

	// valid --until value provided
	flags, err = parseBrowseFlags([]string{"--until=5d"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if want := testNow.AddDate(0, 0, -5); !flags.Until.Equal(want) {
		t.Errorf("Until = %v, want %v", flags.Until, want)
	}
	if flags.UntilLabel != "5d" {
		t.Errorf("UntilLabel = %s, want %s", flags.UntilLabel, "5d")
	}

	// invalid --until value provided
	if _, err := parseBrowseFlags([]string{"--until=5w"}, testNow); err == nil {
		t.Error("expected an error for invalid --until=5w")
	}

	// checks if --since value correctly comes before --until value
	if _, err := parseBrowseFlags([]string{"--since=2d --until=5d"}, testNow); err == nil {
		t.Errorf("expected an error for invalid --since value after --until value")
	}
} 

func TestParseBrowseFlagsAddedBy(t *testing.T) {
	// added-by value not provided
	flags, err := parseBrowseFlags([]string{}, testNow) 
	if err != nil {
		t.Fatal(err) // no error should be returned when added by flag is not included
	}

	// valid added-by value is provided
	flags, err = parseBrowseFlags([]string{"--added-by=alice"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if flags.AddedBy != "alice" {
		t.Errorf("AddedBy = %q, want %q", flags.AddedBy, "alice")
	}
}