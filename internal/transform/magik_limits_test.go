package transform

import (
	"strings"
	"testing"
)

func TestMagickResourceLimitArgs(t *testing.T) {
	args := MagickResourceLimitArgs()
	joined := strings.Join(args, " ")
	for _, want := range []string{"memory", "map", "disk", "area"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("MagickResourceLimitArgs missing %q: %v", want, args)
		}
	}
}

func TestMagickRasterArgs_IncludesLimitsAndFirstIndex(t *testing.T) {
	args := magickRasterArgs("/tmp/in.psd", "/tmp/out.png", 400)
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "memory") {
		t.Fatalf("expected resource limits in args: %v", args)
	}
	if !strings.Contains(joined, "/tmp/in.psd[0]") {
		t.Fatalf("expected first-image index [0]: %v", args)
	}
}
