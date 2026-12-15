package api

import "testing"

func TestParseBytesRange(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		size       int64
		wantStart  int64
		wantEnd    int64
		wantStatus rangeStatus
	}{
		{name: "empty", header: "", size: 100, wantStatus: rangeNone},
		{name: "full open end", header: "bytes=0-", size: 100, wantStart: 0, wantEnd: 99, wantStatus: rangeOK},
		{name: "middle", header: "bytes=10-19", size: 100, wantStart: 10, wantEnd: 19, wantStatus: rangeOK},
		{name: "suffix", header: "bytes=-20", size: 100, wantStart: 80, wantEnd: 99, wantStatus: rangeOK},
		{name: "past end clamped", header: "bytes=90-200", size: 100, wantStart: 90, wantEnd: 99, wantStatus: rangeOK},
		{name: "start past size", header: "bytes=100-", size: 100, wantStatus: rangeUnsatisfiable},
		{name: "start far past size", header: "bytes=999-", size: 100, wantStatus: rangeUnsatisfiable},
		{name: "start equals size with end", header: "bytes=100-150", size: 100, wantStatus: rangeUnsatisfiable},
		// RFC 9110: unparsable or unknown-unit Range headers are ignored (full 200).
		{name: "unknown unit items", header: "items=0-5", size: 100, wantStatus: rangeNone},
		{name: "malformed non-numeric", header: "bytes=abc", size: 100, wantStatus: rangeNone},
		{name: "malformed empty suffix", header: "bytes=-", size: 100, wantStatus: rangeNone},
		{name: "malformed start token", header: "bytes=abc-10", size: 100, wantStatus: rangeNone},
		{name: "malformed end token", header: "bytes=10-abc", size: 100, wantStatus: rangeNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, status := parseBytesRange(tt.header, tt.size)
			if status != tt.wantStatus {
				t.Fatalf("status = %v, want %v", status, tt.wantStatus)
			}
			if tt.wantStatus != rangeOK {
				return
			}
			if start != tt.wantStart || end != tt.wantEnd {
				t.Fatalf("range = %d-%d, want %d-%d", start, end, tt.wantStart, tt.wantEnd)
			}
		})
	}
}
