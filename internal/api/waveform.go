package api

import (
	"io"

	"damask/server/internal/auth"
	dbgen "damask/server/internal/db/gen"
	"damask/server/internal/transform"

	"github.com/gofiber/fiber/v3"
)

type WaveformPeaksResponse struct {
	Peaks []float64 `json:"peaks"`
}

// handleGetAssetWaveform serves precomputed waveform peaks for the asset's current version.
//
// @Summary Get asset waveform peaks
// @Description Returns normalized amplitude peaks for the interactive audio player. Peaks are produced asynchronously by the thumbnail job.
// @Tags Assets
// @Produce json
// @Security BearerAuth
// @Param id path string true "Asset ID"
// @Success 200 {object} WaveformPeaksResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/assets/{id}/waveform [get].
func (s *Server) handleGetAssetWaveform(c fiber.Ctx) error {
	claims := auth.GetClaims(c)
	assetID := c.Params("id")

	if _, err := s.assets.Get(c.Context(), claims.WorkspaceID, assetID); err != nil {
		return ErrorStatusResponse(c, err)
	}

	ver, err := s.readQueries.GetCurrentVersion(c.Context(), assetID)
	if err != nil || ver.WaveformPeaksKey == nil || *ver.WaveformPeaksKey == "" {
		return errRes(c, fiber.StatusNotFound, "waveform peaks not ready")
	}

	return s.sendWaveformPeaks(c, *ver.WaveformPeaksKey)
}

// handleGetVariantWaveform serves precomputed waveform peaks for a variant.
//
// @Summary Get variant waveform peaks
// @Description Returns normalized amplitude peaks for a variant audio player.
// @Tags Variants
// @Produce json
// @Security BearerAuth
// @Param id path string true "Asset ID"
// @Param vid path string true "Variant ID"
// @Success 200 {object} WaveformPeaksResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/assets/{id}/variants/{vid}/waveform [get].
func (s *Server) handleGetVariantWaveform(c fiber.Ctx) error {
	claims := auth.GetClaims(c)
	variantID := c.Params("vid")

	variant, err := s.readQueries.GetVariantByID(c.Context(), dbgen.GetVariantByIDParams{
		ID:          variantID,
		WorkspaceID: claims.WorkspaceID,
	})
	if err != nil || variant.WaveformPeaksKey == nil || *variant.WaveformPeaksKey == "" {
		return errRes(c, fiber.StatusNotFound, "waveform peaks not ready")
	}

	return s.sendWaveformPeaks(c, *variant.WaveformPeaksKey)
}

func (s *Server) sendWaveformPeaks(c fiber.Ctx, peaksKey string) error {
	rc, err := s.storage.Get(c.Context(), peaksKey)
	if err != nil {
		return errRes(c, fiber.StatusNotFound, "waveform peaks not found")
	}
	defer rc.Close()

	raw, err := io.ReadAll(rc)
	if err != nil {
		return errRes(c, fiber.StatusInternalServerError, "failed to read waveform peaks")
	}
	peaks, err := transform.DecodeWaveformPeaksJSON(raw)
	if err != nil {
		return errRes(c, fiber.StatusInternalServerError, "invalid waveform peaks")
	}
	return c.JSON(WaveformPeaksResponse{Peaks: peaks})
}
