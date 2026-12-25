-- Memora schema. There are no user, account, profile or password tables by design.
-- Public identifiers are random hex strings (CHAR(32)). Admin managed catalog rows use BIGINT keys.

CREATE TABLE categories (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  kind ENUM('template','backdrop','sticker','font','frame') NOT NULL,
  slug VARCHAR(64) NOT NULL,
  name VARCHAR(80) NOT NULL,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_categories_kind_slug (kind, slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Admin managed files (never touched by user content cleanup).
CREATE TABLE assets (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  kind ENUM('backdrop','sticker','frame_decor','font','thumbnail') NOT NULL,
  storage_key VARCHAR(255) NOT NULL,
  mime_type VARCHAR(64) NOT NULL,
  size_bytes BIGINT UNSIGNED NOT NULL,
  width INT UNSIGNED NULL,
  height INT UNSIGNED NULL,
  sha256 CHAR(64) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_assets_storage_key (storage_key),
  KEY idx_assets_kind (kind)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE backdrops (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  category_id BIGINT UNSIGNED NULL,
  title VARCHAR(120) NOT NULL,
  description VARCHAR(500) NULL,
  asset_id BIGINT UNSIGNED NOT NULL,
  thumbnail_asset_id BIGINT UNSIGNED NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_backdrops_category (category_id, is_active),
  CONSTRAINT fk_backdrops_category FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE SET NULL,
  CONSTRAINT fk_backdrops_asset FOREIGN KEY (asset_id) REFERENCES assets (id) ON DELETE RESTRICT,
  CONSTRAINT fk_backdrops_thumb FOREIGN KEY (thumbnail_asset_id) REFERENCES assets (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE stickers (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  category_id BIGINT UNSIGNED NULL,
  title VARCHAR(120) NOT NULL,
  tags JSON NULL,
  asset_id BIGINT UNSIGNED NOT NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_stickers_category (category_id, is_active),
  CONSTRAINT fk_stickers_category FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE SET NULL,
  CONSTRAINT fk_stickers_asset FOREIGN KEY (asset_id) REFERENCES assets (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE frames (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  slug VARCHAR(64) NOT NULL,
  title VARCHAR(120) NOT NULL,
  canvas_width INT UNSIGNED NOT NULL,
  canvas_height INT UNSIGNED NOT NULL,
  border_width INT UNSIGNED NOT NULL DEFAULT 0,
  slot_spacing INT UNSIGNED NOT NULL DEFAULT 0,
  background_color CHAR(7) NOT NULL DEFAULT '#FFFFFF',
  decor_asset_id BIGINT UNSIGNED NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uq_frames_slug (slug),
  CONSTRAINT fk_frames_decor FOREIGN KEY (decor_asset_id) REFERENCES assets (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE frame_slots (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  frame_id BIGINT UNSIGNED NOT NULL,
  slot_index TINYINT UNSIGNED NOT NULL,
  x INT NOT NULL,
  y INT NOT NULL,
  width INT UNSIGNED NOT NULL,
  height INT UNSIGNED NOT NULL,
  rotation DECIMAL(6,2) NOT NULL DEFAULT 0,
  aspect_ratio VARCHAR(8) NOT NULL DEFAULT '4:3',
  PRIMARY KEY (id),
  UNIQUE KEY uq_frame_slots (frame_id, slot_index),
  CONSTRAINT fk_frame_slots_frame FOREIGN KEY (frame_id) REFERENCES frames (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE fonts (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  family VARCHAR(80) NOT NULL,
  category VARCHAR(32) NOT NULL DEFAULT 'sans',
  asset_id BIGINT UNSIGNED NOT NULL,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_fonts_family (family),
  CONSTRAINT fk_fonts_asset FOREIGN KEY (asset_id) REFERENCES assets (id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE filters (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  slug VARCHAR(48) NOT NULL,
  title VARCHAR(80) NOT NULL,
  params JSON NOT NULL,
  default_intensity TINYINT UNSIGNED NOT NULL DEFAULT 100,
  sort_order INT NOT NULL DEFAULT 0,
  is_active TINYINT(1) NOT NULL DEFAULT 1,
  PRIMARY KEY (id),
  UNIQUE KEY uq_filters_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE templates (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  slug VARCHAR(80) NOT NULL,
  title VARCHAR(120) NOT NULL,
  category_id BIGINT UNSIGNED NULL,
  frame_id BIGINT UNSIGNED NULL,
  backdrop_id BIGINT UNSIGNED NULL,
  default_font_id BIGINT UNSIGNED NULL,
  mode ENUM('strip','polaroid','custom') NOT NULL DEFAULT 'strip',
  is_published TINYINT(1) NOT NULL DEFAULT 0,
  uses_count INT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uq_templates_slug (slug),
  KEY idx_templates_published (is_published, category_id),
  CONSTRAINT fk_templates_category FOREIGN KEY (category_id) REFERENCES categories (id) ON DELETE SET NULL,
  CONSTRAINT fk_templates_frame FOREIGN KEY (frame_id) REFERENCES frames (id) ON DELETE SET NULL,
  CONSTRAINT fk_templates_backdrop FOREIGN KEY (backdrop_id) REFERENCES backdrops (id) ON DELETE SET NULL,
  CONSTRAINT fk_templates_font FOREIGN KEY (default_font_id) REFERENCES fonts (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE template_elements (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  template_id BIGINT UNSIGNED NOT NULL,
  element_type ENUM('sticker','text') NOT NULL,
  sticker_id BIGINT UNSIGNED NULL,
  props JSON NOT NULL,
  z_index INT NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  KEY idx_template_elements_template (template_id, z_index),
  CONSTRAINT fk_template_elements_template FOREIGN KEY (template_id) REFERENCES templates (id) ON DELETE CASCADE,
  CONSTRAINT fk_template_elements_sticker FOREIGN KEY (sticker_id) REFERENCES stickers (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- User content. A session is anonymous: access is proven by a secret token whose hash is stored here.
CREATE TABLE photo_sessions (
  id CHAR(32) NOT NULL,
  access_token_hash CHAR(64) NOT NULL,
  kind ENUM('solo','group') NOT NULL DEFAULT 'solo',
  title VARCHAR(80) NULL,
  mode ENUM('strip','polaroid','custom') NOT NULL DEFAULT 'strip',
  photo_count TINYINT UNSIGNED NOT NULL DEFAULT 1,
  status ENUM('active','completed') NOT NULL DEFAULT 'active',
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  last_active_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  expires_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  KEY idx_photo_sessions_expires (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE photos (
  id CHAR(32) NOT NULL,
  session_id CHAR(32) NOT NULL,
  slot_index TINYINT UNSIGNED NOT NULL,
  participant_id CHAR(32) NOT NULL DEFAULT '',
  original_key VARCHAR(255) NOT NULL,
  preview_key VARCHAR(255) NOT NULL,
  mime_type VARCHAR(32) NOT NULL,
  size_bytes BIGINT UNSIGNED NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_photos_slot (session_id, participant_id, slot_index),
  CONSTRAINT fk_photos_session FOREIGN KEY (session_id) REFERENCES photo_sessions (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE photobooth_rooms (
  id CHAR(32) NOT NULL,
  code CHAR(8) NOT NULL,
  capacity TINYINT UNSIGNED NOT NULL,
  status ENUM('waiting','capturing','composing','completed','closed','expired') NOT NULL DEFAULT 'waiting',
  is_locked TINYINT(1) NOT NULL DEFAULT 0,
  photos_per_person TINYINT UNSIGNED NOT NULL DEFAULT 1,
  countdown_seconds TINYINT UNSIGNED NOT NULL DEFAULT 3,
  session_id CHAR(32) NULL,
  host_participant_id CHAR(32) NOT NULL,
  host_token_hash CHAR(64) NOT NULL,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  last_activity_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  expires_at DATETIME(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_rooms_code (code),
  KEY idx_rooms_expires (expires_at),
  CONSTRAINT chk_rooms_capacity CHECK (capacity IN (2, 4, 8)),
  CONSTRAINT fk_rooms_session FOREIGN KEY (session_id) REFERENCES photo_sessions (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Display names live only as long as the room (cascade delete).
CREATE TABLE room_submissions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  room_id CHAR(32) NOT NULL,
  participant_id CHAR(32) NOT NULL,
  display_name VARCHAR(40) NOT NULL,
  submitted_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_room_submissions (room_id, participant_id),
  CONSTRAINT fk_room_submissions_room FOREIGN KEY (room_id) REFERENCES photobooth_rooms (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE compositions (
  id CHAR(32) NOT NULL,
  session_id CHAR(32) NOT NULL,
  template_id BIGINT UNSIGNED NULL,
  mode ENUM('strip','polaroid','custom') NOT NULL DEFAULT 'strip',
  canvas_width INT UNSIGNED NOT NULL,
  canvas_height INT UNSIGNED NOT NULL,
  canvas_json JSON NOT NULL,
  export_key VARCHAR(255) NULL,
  preview_key VARCHAR(255) NULL,
  version INT UNSIGNED NOT NULL DEFAULT 1,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_compositions_session (session_id),
  CONSTRAINT fk_compositions_session FOREIGN KEY (session_id) REFERENCES photo_sessions (id) ON DELETE CASCADE,
  CONSTRAINT fk_compositions_template FOREIGN KEY (template_id) REFERENCES templates (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE composition_elements (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  composition_id CHAR(32) NOT NULL,
  element_type ENUM('photo','sticker','text','shape') NOT NULL,
  z_index INT NOT NULL DEFAULT 0,
  props JSON NOT NULL,
  photo_id CHAR(32) NULL,
  sticker_id BIGINT UNSIGNED NULL,
  PRIMARY KEY (id),
  KEY idx_composition_elements (composition_id, z_index),
  CONSTRAINT fk_ce_composition FOREIGN KEY (composition_id) REFERENCES compositions (id) ON DELETE CASCADE,
  CONSTRAINT fk_ce_photo FOREIGN KEY (photo_id) REFERENCES photos (id) ON DELETE SET NULL,
  CONSTRAINT fk_ce_sticker FOREIGN KEY (sticker_id) REFERENCES stickers (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- The share token appears only in the URL. Only its SHA-256 hash is stored.
CREATE TABLE shared_links (
  id CHAR(32) NOT NULL,
  token_hash CHAR(64) NOT NULL,
  composition_id CHAR(32) NOT NULL,
  caption VARCHAR(200) NULL,
  visibility ENUM('public','private') NOT NULL DEFAULT 'public',
  guestbook_enabled TINYINT(1) NOT NULL DEFAULT 0,
  guestbook_public TINYINT(1) NOT NULL DEFAULT 1,
  allow_anonymous TINYINT(1) NOT NULL DEFAULT 1,
  accepting_messages TINYINT(1) NOT NULL DEFAULT 1,
  expires_at DATETIME(3) NOT NULL,
  revoked_at DATETIME(3) NULL,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  UNIQUE KEY uq_shared_links_token (token_hash),
  KEY idx_shared_links_expires (expires_at),
  KEY idx_shared_links_composition (composition_id),
  CONSTRAINT fk_shared_links_composition FOREIGN KEY (composition_id) REFERENCES compositions (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE guestbook_entries (
  id CHAR(32) NOT NULL,
  shared_link_id CHAR(32) NOT NULL,
  author_name VARCHAR(40) NOT NULL,
  message VARCHAR(500) NOT NULL,
  is_hidden TINYINT(1) NOT NULL DEFAULT 0,
  report_count INT UNSIGNED NOT NULL DEFAULT 0,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  KEY idx_guestbook_entries_link (shared_link_id, created_at),
  CONSTRAINT fk_guestbook_entries_link FOREIGN KEY (shared_link_id) REFERENCES shared_links (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Reactions are plain counters, so nothing identifies who reacted.
CREATE TABLE guestbook_reactions (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  entry_id CHAR(32) NOT NULL,
  emoji VARCHAR(16) NOT NULL,
  reaction_count INT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  UNIQUE KEY uq_guestbook_reactions (entry_id, emoji),
  CONSTRAINT fk_guestbook_reactions_entry FOREIGN KEY (entry_id) REFERENCES guestbook_entries (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE system_settings (
  setting_key VARCHAR(64) NOT NULL,
  setting_value VARCHAR(512) NOT NULL,
  updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (setting_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Sensitive admin operations. Stores no IP address.
CREATE TABLE admin_audit_log (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  action VARCHAR(64) NOT NULL,
  target VARCHAR(120) NOT NULL DEFAULT '',
  detail JSON NULL,
  created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)),
  PRIMARY KEY (id),
  KEY idx_audit_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
