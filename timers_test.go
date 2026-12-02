package main

import "testing"

func TestParseContinuousArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantCSV   string
		wantMin   int
		wantMax   int
		wantError bool
	}{
		{"defaults", []string{"t.csv"}, "t.csv", 60, 600, false},
		{"flags after csv", []string{"t.csv", "--min", "5", "--max", "30"}, "t.csv", 5, 30, false},
		{"flags before csv", []string{"--min=10", "-max=60", "t.csv"}, "t.csv", 10, 60, false},
		{"exact floor and ceiling", []string{"t.csv", "--min", "5", "--max", "3600"}, "t.csv", 5, 3600, false},
		{"max at 6x min", []string{"t.csv", "--min", "100", "--max", "600"}, "t.csv", 100, 600, false},
		{"only max lowered", []string{"t.csv", "--max", "360"}, "t.csv", 60, 360, false},
		{"min below floor", []string{"t.csv", "--min", "4", "--max", "60"}, "", 0, 0, true},
		{"max above ceiling", []string{"t.csv", "--max", "3601"}, "", 0, 0, true},
		{"max under 6x min", []string{"t.csv", "--min", "10", "--max", "59"}, "", 0, 0, true},
		{"only min raised, max auto-raised", []string{"t.csv", "--min", "120"}, "t.csv", 120, 720, false},
		{"min at ceiling, max auto-raised to 30m", []string{"t.csv", "--min", "300"}, "t.csv", 300, 1800, false},
		{"min above ceiling", []string{"t.csv", "--min", "301", "--max", "3600"}, "", 0, 0, true},
		{"explicit max still checked against ratio", []string{"t.csv", "--min", "120", "--max", "600"}, "", 0, 0, true},
		{"missing csv", []string{"--min", "5", "--max", "30"}, "", 0, 0, true},
		{"two csvs", []string{"a.csv", "b.csv"}, "", 0, 0, true},
		{"missing value", []string{"t.csv", "--min"}, "", 0, 0, true},
		{"non-number", []string{"t.csv", "--min", "abc"}, "", 0, 0, true},
		{"unknown flag", []string{"t.csv", "--fast"}, "", 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			csv, min, max, err := parseContinuousArgs(tt.args)
			if tt.wantError {
				if err == nil {
					t.Fatalf("expected error, got csv=%q min=%d max=%d", csv, min, max)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if csv != tt.wantCSV || min != tt.wantMin || max != tt.wantMax {
				t.Fatalf("got (%q, %d, %d), want (%q, %d, %d)", csv, min, max, tt.wantCSV, tt.wantMin, tt.wantMax)
			}
		})
	}
}
