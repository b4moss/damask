package jobs

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	dbgen "damask/server/internal/db/gen"
	"damask/server/internal/transform"
)

func (s *JobServer) storeVersionWaveformPeaks(
	ctx context.Context,
	workspaceID, assetID, versionID string,
	peaks []float64,
) {
	if len(peaks) == 0 {
		return
	}
	raw, err := transform.EncodeWaveformPeaksJSON(peaks)
	if err != nil {
		slog.WarnContext(ctx, "encode version waveform peaks", "version_id", versionID, "error", err)
		return
	}
	peaksKey := fmt.Sprintf("%s/%s/versions/%s/waveform.peaks.json", workspaceID, assetID, versionID)
	if err = s.storage.Put(ctx, peaksKey, bytes.NewReader(raw)); err != nil {
		slog.WarnContext(ctx, "store version waveform peaks", "version_id", versionID, "error", err)
		return
	}
	if err = s.queries.SetVersionWaveformPeaks(ctx, dbgen.SetVersionWaveformPeaksParams{
		WaveformPeaksKey: &peaksKey,
		ID:               versionID,
	}); err != nil {
		slog.WarnContext(ctx, "set version waveform peaks key", "version_id", versionID, "error", err)
	}
}

func (s *JobServer) storeVariantWaveformPeaks(
	ctx context.Context,
	workspaceID, assetID, variantID string,
	peaks []float64,
) {
	if len(peaks) == 0 {
		return
	}
	raw, err := transform.EncodeWaveformPeaksJSON(peaks)
	if err != nil {
		slog.WarnContext(ctx, "encode variant waveform peaks", "variant_id", variantID, "error", err)
		return
	}
	peaksKey := fmt.Sprintf("%s/%s/variants/%s/waveform.peaks.json", workspaceID, assetID, variantID)
	if err = s.storage.Put(ctx, peaksKey, bytes.NewReader(raw)); err != nil {
		slog.WarnContext(ctx, "store variant waveform peaks", "variant_id", variantID, "error", err)
		return
	}
	if err = s.queries.SetVariantWaveformPeaks(ctx, dbgen.SetVariantWaveformPeaksParams{
		WaveformPeaksKey: &peaksKey,
		ID:               variantID,
	}); err != nil {
		slog.WarnContext(ctx, "set variant waveform peaks key", "variant_id", variantID, "error", err)
	}
}
