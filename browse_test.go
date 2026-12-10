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
				t.Fatalf("parseSince(%q) error is %v, want error %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && !res.Equal(tt.want) {
				t.Errorf("parseSince(%q) is %v, want error %v", tt.input, res, tt.wantErr)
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
		t.Errorf("Since is %v, want %v", flags.Since, want)
	}
	if flags.SinceLabel != "5d" {
		t.Errorf("SinceLabel is %s, want %s", flags.SinceLabel, "5d")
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
		t.Errorf("Until is %v, want %v", flags.Until, want)
	}
	if flags.UntilLabel != "5d" {
		t.Errorf("UntilLabel is %s, want %s", flags.UntilLabel, "5d")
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
		t.Errorf("AddedBy is %q, want %q", flags.AddedBy, "alice")
	}
}

func TestParseBrowseFlagsSort(t *testing.T) {
	// value not provided
	flags, err := parseBrowseFlags([]string{}, testNow) 
	if err != nil {
		t.Fatal(err)
	}
	if flags.Sort != "published" {
		t.Errorf("expected default value of 'published' when sort flag is unspecified, instead got: %s", flags.Sort)
	}

	// valid sort value is provided
	flags, err = parseBrowseFlags([]string{"--sort=title"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if flags.Sort != "title" {
		t.Errorf("Sort is %q, want %q", flags.Sort, "title")
	}

	// invalid sort value is provided
	flags, err = parseBrowseFlags([]string{"--sort=apple"}, testNow)
	if err == nil {
		t.Errorf("expected error on invalid value %s", "apple")
	}
}

func TestParseBrowseFlagsLimit(t *testing.T) {
	// value not provided
	flags, err := parseBrowseFlags([]string{}, testNow) 
	if err != nil {
		t.Fatal(err)
	}
	if flags.Limit != 5 {
		t.Errorf("expected default value of 5 when sort flag is unspecified, instead got: %d", flags.Limit)
	}

	// valid value is provided
	flags, err = parseBrowseFlags([]string{"--limit=10"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if flags.Limit != 10 {
		t.Errorf("Limit is %d, want %d", flags.Limit, 10)
	}
}

func TestParseBrowseFlagsOrder(t *testing.T) {
	// value not provided
	flags, err := parseBrowseFlags([]string{}, testNow) 
	if err != nil {
		t.Fatal(err)
	}
	// check for default order values based on sort values
	switch flags.Sort {
	case "published" :
		if flags.SortOrder != "desc" {
			t.Errorf("expected default order value of 'desc' when sorted by published, instead got: %s", flags.SortOrder)
		}
	case "title" :
		if flags.SortOrder != "asc" {
			t.Errorf("expected default order value of 'asc' when sorted by title, instead got: %s", flags.SortOrder)
		}
	case "feed" :
		if flags.SortOrder != "asc" {
			t.Errorf("expected default order value of 'asc' when sorted by feed, instead got: %s", flags.SortOrder)
		}
	}

	// valid value is provided
	flags, err = parseBrowseFlags([]string{"--order=asc"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if flags.SortOrder != "asc" {
		t.Errorf("Order is %s, want %s", flags.SortOrder, "asc")
	}
	
	// valid value is provided
	flags, err = parseBrowseFlags([]string{"--order=desc"}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if flags.SortOrder != "desc" {
		t.Errorf("Order is %s, want %s", flags.SortOrder, "desc")
	}

	// invalid value is provided
	flags, err = parseBrowseFlags([]string{"--order=gesc"}, testNow)
	if err == nil {
		t.Errorf("expected error on invalid order value %s", "gesc")
	}
}
