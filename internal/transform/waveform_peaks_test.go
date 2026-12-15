package transform

import (
	"bytes"
	"context"
	"math"
	"os"
	"testing"
)

func TestDownsamplePeaks_BucketsMaxAbs(t *testing.T) {
	samples := []float64{0.1, -0.9, 0.2, 0.4, -0.3, 0.8}
	got := DownsamplePeaks(samples, 3)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	// Bucket 0: |0.1|, |0.9| → 0.9
	// Bucket 1: |0.2|, |0.4| → 0.4
	// Bucket 2: |0.3|, |0.8| → 0.8
	want := []float64{0.9, 0.4, 0.8}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("peaks[%d] = %v, want %v (got=%v)", i, got[i], want[i], got)
		}
	}

	norm := NormalizePeaks(got)
	if math.Abs(norm[0]-1) > 1e-9 {
		t.Fatalf("normalized max = %v, want 1", norm[0])
	}
}

func TestDownsamplePeaks_Empty(t *testing.T) {
	if got := DownsamplePeaks(nil, 8); got == nil || len(got) != 0 {
		t.Fatalf("empty input: got %#v", got)
	}
}

func TestAudioWaveform_ReturnsPeaks(t *testing.T) {
	requireFFmpeg(t)

	src, err := os.Open(testdataPath(t, "sample_audio_loud.mp3"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer src.Close()

	result, err := NewTransformer().AudioWaveform(context.Background(), src, "audio/mpeg")
	if err != nil {
		t.Fatalf("AudioWaveform: %v", err)
	}
	if len(result.PNG) == 0 {
		t.Fatal("expected PNG bytes")
	}
	if result.ContentType != MimeImagePNG {
		t.Fatalf("content type = %q, want %q", result.ContentType, MimeImagePNG)
	}
	if len(result.Peaks) < 32 {
		t.Fatalf("expected at least 32 peaks, got %d", len(result.Peaks))
	}
	var max float64
	for _, p := range result.Peaks {
		if p < 0 || p > 1 {
			t.Fatalf("peak %v out of range [0,1]", p)
		}
		if p > max {
			max = p
		}
	}
	if max <= 0 {
		t.Fatal("expected some non-zero peaks")
	}
}

func TestEncodeWaveformPeaksJSON_RoundTrip(t *testing.T) {
	peaks := []float64{0, 0.5, 1}
	raw, err := EncodeWaveformPeaksJSON(peaks)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !bytes.Contains(raw, []byte(`"peaks"`)) {
		t.Fatalf("expected peaks key in JSON: %s", raw)
	}
	got, err := DecodeWaveformPeaksJSON(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != len(peaks) {
		t.Fatalf("len = %d, want %d", len(got), len(peaks))
	}
	for i := range peaks {
		if got[i] != peaks[i] {
			t.Fatalf("got[%d]=%v want %v", i, got[i], peaks[i])
		}
	}
}
