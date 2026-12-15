package api

import "testing"

func TestParseBytesRange(t *testing.T) {
	tests := []struct {
		name      string
		header    string
		size      int64
		wantStart int64
		wantEnd   int64
		wantOK    bool
	}{
		{name: "empty", header: "", size: 100, wantOK: false},
		{name: "full open end", header: "bytes=0-", size: 100, wantStart: 0, wantEnd: 99, wantOK: true},
		{name: "middle", header: "bytes=10-19", size: 100, wantStart: 10, wantEnd: 19, wantOK: true},
		{name: "suffix", header: "bytes=-20", size: 100, wantStart: 80, wantEnd: 99, wantOK: true},
		{name: "past end clamped", header: "bytes=90-200", size: 100, wantStart: 90, wantEnd: 99, wantOK: true},
		{name: "start past size", header: "bytes=100-", size: 100, wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, ok := parseBytesRange(tt.header, tt.size)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if !tt.wantOK {
				return
			}
			if start != tt.wantStart || end != tt.wantEnd {
				t.Fatalf("range = %d-%d, want %d-%d", start, end, tt.wantStart, tt.wantEnd)
			}
		})
	}
}
