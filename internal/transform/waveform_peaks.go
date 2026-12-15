package transform

import (
	"encoding/json"
	"fmt"
)

// DefaultWaveformPeakCount is the number of amplitude buckets stored for the
// interactive detail-page waveform. Enough for a wide canvas without a large payload.
const DefaultWaveformPeakCount = 800

// AudioWaveformResult holds the static PNG preview and normalized peaks for seeking.
type AudioWaveformResult struct {
	PNG         []byte
	ContentType string
	Peaks       []float64
}

type waveformPeaksPayload struct {
	Peaks []float64 `json:"peaks"`
}

// DownsamplePeaks reduces samples into n buckets using the max absolute value in each.
// Values are assumed already in a useful amplitude scale; the result is not re-normalized.
func DownsamplePeaks(samples []float64, n int) []float64 {
	// Stub: intentionally incomplete so the TDD red commit fails until implemented.
	_ = samples
	_ = n
	return nil
}

// EncodeWaveformPeaksJSON serializes peaks for storage beside the waveform PNG.
func EncodeWaveformPeaksJSON(peaks []float64) ([]byte, error) {
	if peaks == nil {
		peaks = []float64{}
	}
	return json.Marshal(waveformPeaksPayload{Peaks: peaks})
}

// DecodeWaveformPeaksJSON parses a stored peaks payload.
func DecodeWaveformPeaksJSON(raw []byte) ([]float64, error) {
	var p waveformPeaksPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("decode waveform peaks: %w", err)
	}
	if p.Peaks == nil {
		p.Peaks = []float64{}
	}
	return p.Peaks, nil
}
