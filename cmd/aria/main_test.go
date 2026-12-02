package main

import (
	"testing"
	"time"

	"github.com/meghamahna/SCIMage/internal/aria"
)

// -since is bounded by the widest window the console offers: a full batch is
// counted uncapped, so an unbounded window would scan the whole audit log.
func TestParseSince(t *testing.T) {
	tests := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"24h", 24 * time.Hour, false},
		{"7d", 7 * 24 * time.Hour, false},
		{"30d", aria.MaxWindow, false},
		{"720h", aria.MaxWindow, false},
		{"31d", 0, true},
		{"721h", 0, true},
		{"36500d", 0, true},
		{"9999999999999d", 0, true}, // would overflow time.Duration if multiplied first
		{"0d", 0, true},
		{"-1h", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := parseSince(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseSince(%q) = %v, want an error", tc.in, got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("parseSince(%q) = %v, %v; want %v", tc.in, got, err, tc.want)
			}
		})
	}
}
