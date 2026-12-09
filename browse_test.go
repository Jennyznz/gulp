package main

import (
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.Local)

func TestParseSince(t *testing.T) {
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
			res, err := parseSince(tt.input, testNow)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseSince(%q) error = %v, want error %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && !res.Equal(tt.want) {
				t.Errorf("parseSince(%q) = %v, want error %v", tt.input, res, tt.wantErr)
			}
		})
	}
}

