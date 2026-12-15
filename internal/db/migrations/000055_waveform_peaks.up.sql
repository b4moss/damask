-- Store server-computed audio waveform peaks beside the showwavespic PNG.
-- Peaks are produced asynchronously by the thumbnail jobs (version + variant).

ALTER TABLE asset_versions ADD COLUMN waveform_peaks_key TEXT;
ALTER TABLE variants ADD COLUMN waveform_peaks_key TEXT;
