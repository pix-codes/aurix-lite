package search

import "testing"

func TestParseAmountQuery(t *testing.T) {
	tests := []struct {
		raw    string
		want   int64
		wantOK bool
	}{
		{"1000", 1000, true},
		{"10.00", 1000, true},
		{"123.45", 12345, true},
		{"10.1", 0, false},
		{"abc", 0, false},
		{"-1", 0, false},
	}
	for _, tt := range tests {
		got, ok := parseAmountQuery(tt.raw)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("parseAmountQuery(%q) = %d/%v, want %d/%v", tt.raw, got, ok, tt.want, tt.wantOK)
		}
	}
}
