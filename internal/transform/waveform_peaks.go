package transform

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
)

// DefaultWaveformPeakCount is the number of amplitude buckets stored for the
// interactive detail-page waveform. Enough for a wide canvas without a large payload.
const DefaultWaveformPeakCount = 800

// audioPeaksSampleRate is the mono PCM rate used when extracting peaks with ffmpeg.
const audioPeaksSampleRate = 8000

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
func DownsamplePeaks(samples []float64, n int) []float64 {
	if n <= 0 || len(samples) == 0 {
		return []float64{}
	}
	out := make([]float64, n)
	bucketSize := float64(len(samples)) / float64(n)
	for i := 0; i < n; i++ {
		start := int(math.Floor(float64(i) * bucketSize))
		end := int(math.Floor(float64(i+1) * bucketSize))
		if end <= start {
			end = start + 1
		}
		if end > len(samples) {
			end = len(samples)
		}
		var maxAbs float64
		for _, v := range samples[start:end] {
			a := math.Abs(v)
			if a > maxAbs {
				maxAbs = a
			}
		}
		out[i] = maxAbs
	}
	return out
}

// NormalizePeaks scales peaks into [0, 1] against the global maximum.
func NormalizePeaks(peaks []float64) []float64 {
	if len(peaks) == 0 {
		return []float64{}
	}
	var max float64
	for _, p := range peaks {
		if p > max {
			max = p
		}
	}
	out := make([]float64, len(peaks))
	if max <= 0 {
		return out
	}
	for i, p := range peaks {
		out[i] = p / max
	}
	return out
}

// PeaksFromPCM16LE converts little-endian mono PCM s16le bytes into normalized peaks.
func PeaksFromPCM16LE(pcm []byte, numPeaks int) []float64 {
	if len(pcm) < 2 || numPeaks <= 0 {
		return []float64{}
	}
	n := len(pcm) / 2
	samples := make([]float64, n)
	for i := 0; i < n; i++ {
		samples[i] = float64(int16(binary.LittleEndian.Uint16(pcm[i*2:]))) / 32768.0
	}
	return NormalizePeaks(DownsamplePeaks(samples, numPeaks))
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
