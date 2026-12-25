-- Phase 3: what a photo session needs while photos are being taken.
ALTER TABLE photo_sessions
  ADD COLUMN template_id BIGINT UNSIGNED NULL AFTER mode,
  ADD COLUMN backdrop_id BIGINT UNSIGNED NULL AFTER template_id,
  ADD COLUMN countdown_seconds TINYINT UNSIGNED NOT NULL DEFAULT 3 AFTER backdrop_id,
  ADD CONSTRAINT fk_photo_sessions_template FOREIGN KEY (template_id) REFERENCES templates (id) ON DELETE SET NULL,
  ADD CONSTRAINT fk_photo_sessions_backdrop FOREIGN KEY (backdrop_id) REFERENCES backdrops (id) ON DELETE SET NULL;

ALTER TABLE photos
  ADD COLUMN width INT UNSIGNED NOT NULL DEFAULT 0 AFTER size_bytes,
  ADD COLUMN height INT UNSIGNED NOT NULL DEFAULT 0 AFTER width;
