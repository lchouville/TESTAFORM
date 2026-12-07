-- TESTAFORM / BVAN — MPD (MySQL 8), généré depuis la bibliothèque de données.
-- Identique à database/schema.sql : modifier le modèle ici, puis régénérer schema.sql.

SET NAMES utf8mb4;

CREATE TABLE role (
  id          CHAR(36) NOT NULL DEFAULT (UUID()),
  name        VARCHAR(50) NOT NULL,
  description VARCHAR(255) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_role_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE plan (
  id                      CHAR(36) NOT NULL DEFAULT (UUID()),
  name                    VARCHAR(100) NOT NULL,
  valid_from              DATE NOT NULL,
  valid_to                DATE NOT NULL,
  included_sessions       INT UNSIGNED NOT NULL,
  included_participants   INT UNSIGNED NOT NULL,
  extra_session_price     DECIMAL(10,2) NULL,
  extra_participant_price DECIMAL(10,2) NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE organization (
  id             CHAR(36) NOT NULL DEFAULT (UUID()),
  name           VARCHAR(150) NOT NULL,
  type           ENUM('club','company','school','local_authority','association','other') NULL,
  contact_name   VARCHAR(150) NULL,
  contact_email  VARCHAR(150) NULL,
  phone          VARCHAR(30) NULL,
  export_allowed BOOLEAN NOT NULL DEFAULT FALSE,
  agreement_date DATE NULL,
  plan_id        CHAR(36) NULL,
  PRIMARY KEY (id),
  CONSTRAINT fk_organization_plan FOREIGN KEY (plan_id) REFERENCES plan(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE app_user (
  id              CHAR(36) NOT NULL DEFAULT (UUID()),
  last_name       VARCHAR(100) NOT NULL,
  first_name      VARCHAR(100) NOT NULL,
  email           VARCHAR(150) NOT NULL,
  password_hash   VARCHAR(255) NULL,
  is_active       BOOLEAN NOT NULL DEFAULT TRUE,
  permissions     JSON NULL,
  created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  last_login_at   DATETIME NULL,
  organization_id CHAR(36) NULL,
  role_id         CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_app_user_email (email),
  CONSTRAINT fk_app_user_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE SET NULL,
  CONSTRAINT fk_app_user_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE user_session (
  token_hash CHAR(64) NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at DATETIME NOT NULL,
  user_id    CHAR(36) NOT NULL,
  PRIMARY KEY (token_hash),
  KEY idx_user_session_user (user_id),
  KEY idx_user_session_expires (expires_at),
  CONSTRAINT fk_user_session_user FOREIGN KEY (user_id) REFERENCES app_user(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE test_session (
  id                        CHAR(36) NOT NULL DEFAULT (UUID()),
  name                      VARCHAR(150) NOT NULL,
  session_date              DATE NOT NULL,
  location                  VARCHAR(200) NULL,
  category                  ENUM('event','group','education') NOT NULL,
  staff                     TEXT NULL,
  status                    ENUM('draft','in_progress','closed') NOT NULL DEFAULT 'draft',
  participant_entry_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  organization_id           CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  KEY idx_test_session_date (session_date),
  CONSTRAINT fk_test_session_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE participant_group (
  id              CHAR(36) NOT NULL DEFAULT (UUID()),
  name            VARCHAR(100) NOT NULL,
  organization_id CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_participant_group_org_name (organization_id, name),
  CONSTRAINT fk_participant_group_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE participant (
  id                 CHAR(36) NOT NULL DEFAULT (UUID()),
  last_name          VARCHAR(100) NOT NULL,
  first_name         VARCHAR(100) NOT NULL,
  birth_date         DATE NOT NULL,
  sex                ENUM('F','M') NOT NULL,
  email              VARCHAR(150) NULL,
  height_cm          DECIMAL(5,1) NOT NULL,
  weight_kg          DECIMAL(5,1) NOT NULL,
  bmi                DECIMAL(4,1) GENERATED ALWAYS AS (ROUND(weight_kg / POW(height_cm / 100, 2), 1)) STORED NULL,
  organization_label VARCHAR(150) NULL,
  class_label        VARCHAR(100) NULL,
  is_licensed        BOOLEAN NULL,
  sport              VARCHAR(100) NULL,
  info_status        ENUM('pending_validation','validated') NOT NULL DEFAULT 'validated',
  access_token_hash  CHAR(64) NOT NULL,
  entry_source       ENUM('excel_import','manual','participant_form') NOT NULL,
  organization_id    CHAR(36) NOT NULL,
  group_id           CHAR(36) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_participant_access_token_hash (access_token_hash),
  CONSTRAINT fk_participant_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE CASCADE,
  CONSTRAINT fk_participant_group FOREIGN KEY (group_id) REFERENCES participant_group(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE physical_quality (
  id            CHAR(36) NOT NULL DEFAULT (UUID()),
  name          VARCHAR(100) NOT NULL,
  description   TEXT NULL,
  display_order INT NOT NULL DEFAULT 0,
  is_active     BOOLEAN NOT NULL DEFAULT TRUE,
  PRIMARY KEY (id),
  UNIQUE KEY uq_physical_quality_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE physical_test (
  id                  CHAR(36) NOT NULL DEFAULT (UUID()),
  name                VARCHAR(150) NOT NULL,
  description         TEXT NULL,
  instructions        TEXT NULL,
  equipment           TEXT NULL,
  unit                VARCHAR(20) NOT NULL,
  direction           ENUM('higher_is_better','lower_is_better') NOT NULL,
  video_url           VARCHAR(500) NULL,
  is_optional         BOOLEAN NOT NULL DEFAULT FALSE,
  physical_quality_id CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  CONSTRAINT fk_physical_test_physical_quality FOREIGN KEY (physical_quality_id) REFERENCES physical_quality(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE age_band (
  code    VARCHAR(5) NOT NULL,
  age_min TINYINT UNSIGNED NOT NULL,
  age_max TINYINT UNSIGNED NULL,
  PRIMARY KEY (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE level (
  id          CHAR(36) NOT NULL DEFAULT (UUID()),
  level_order TINYINT UNSIGNED NOT NULL,
  label       VARCHAR(100) NOT NULL,
  badge       VARCHAR(50) NULL,
  color       CHAR(7) NULL,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  PRIMARY KEY (id),
  UNIQUE KEY uq_level_level_order (level_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE scoring_grid (
  id              CHAR(36) NOT NULL DEFAULT (UUID()),
  sex             ENUM('F','M') NOT NULL,
  threshold       DECIMAL(10,2) NOT NULL,
  comparator      ENUM('>=','<=') NOT NULL,
  recommendations TEXT NULL,
  test_id         CHAR(36) NOT NULL,
  level_id        CHAR(36) NOT NULL,
  age_band_code   VARCHAR(5) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_scoring_grid (test_id, age_band_code, sex, level_id),
  CONSTRAINT fk_scoring_grid_test FOREIGN KEY (test_id) REFERENCES physical_test(id) ON DELETE CASCADE,
  CONSTRAINT fk_scoring_grid_level FOREIGN KEY (level_id) REFERENCES level(id) ON DELETE RESTRICT,
  CONSTRAINT fk_scoring_grid_age_band_code FOREIGN KEY (age_band_code) REFERENCES age_band(code) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE age_display_label (
  id            CHAR(36) NOT NULL DEFAULT (UUID()),
  label         VARCHAR(20) NOT NULL,
  age_min       TINYINT UNSIGNED NOT NULL,
  age_max       TINYINT UNSIGNED NOT NULL,
  age_band_code VARCHAR(5) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_age_display_label_label (label),
  CONSTRAINT fk_age_display_label_age_band_code FOREIGN KEY (age_band_code) REFERENCES age_band(code) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE result (
  id                 CHAR(36) NOT NULL DEFAULT (UUID()),
  performance        DECIMAL(10,2) NOT NULL,
  progress_potential ENUM('essential','necessary','possible','reached') NULL,
  status             ENUM('pending_validation','validated','corrected','rejected') NOT NULL DEFAULT 'pending_validation',
  entered_by         ENUM('staff','participant') NOT NULL,
  entered_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  validated_at       DATETIME NULL,
  participant_id     CHAR(36) NOT NULL,
  test_id            CHAR(36) NOT NULL,
  level_id           CHAR(36) NULL,
  validated_by_id    CHAR(36) NULL,
  session_id         CHAR(36) NOT NULL, -- dénormalisé (requêtes stats)
  PRIMARY KEY (id),
  UNIQUE KEY uq_result_participant_test_session (participant_id, test_id, session_id),
  CONSTRAINT fk_result_participant FOREIGN KEY (participant_id) REFERENCES participant(id) ON DELETE CASCADE,
  CONSTRAINT fk_result_test FOREIGN KEY (test_id) REFERENCES physical_test(id) ON DELETE RESTRICT,
  CONSTRAINT fk_result_level FOREIGN KEY (level_id) REFERENCES level(id) ON DELETE SET NULL,
  CONSTRAINT fk_result_validated_by FOREIGN KEY (validated_by_id) REFERENCES app_user(id) ON DELETE SET NULL,
  CONSTRAINT fk_result_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE result_sheet (
  id             CHAR(36) NOT NULL DEFAULT (UUID()),
  generated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  summary        TEXT NULL,
  stars          TINYINT UNSIGNED NULL,
  pdf_url        VARCHAR(500) NULL,
  image_url      VARCHAR(500) NULL,
  qr_code        VARCHAR(500) NULL,
  sent_at        DATETIME NULL,
  participant_id CHAR(36) NOT NULL,
  session_id     CHAR(36) NOT NULL, -- dénormalisé (requêtes stats)
  PRIMARY KEY (id),
  UNIQUE KEY uq_result_sheet_participant_id (participant_id),
  CONSTRAINT chk_result_sheet_stars CHECK (stars BETWEEN 1 AND 5),
  CONSTRAINT fk_result_sheet_participant FOREIGN KEY (participant_id) REFERENCES participant(id) ON DELETE CASCADE,
  CONSTRAINT fk_result_sheet_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE invoice (
  id                 CHAR(36) NOT NULL DEFAULT (UUID()),
  period_start       DATE NOT NULL,
  period_end         DATE NOT NULL,
  sessions_count     INT UNSIGNED NOT NULL DEFAULT 0,
  participants_count INT UNSIGNED NOT NULL DEFAULT 0,
  estimated_amount   DECIMAL(10,2) NOT NULL DEFAULT 0,
  status             ENUM('not_invoiced','to_invoice','sent','paid','reminder_due','cancelled') NOT NULL DEFAULT 'not_invoiced',
  organization_id    CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  CONSTRAINT fk_invoice_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE consent (
  id             CHAR(36) NOT NULL DEFAULT (UUID()),
  consent_type   ENUM('result','newsletter') NOT NULL,
  accepted       BOOLEAN NOT NULL,
  consented_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  participant_id CHAR(36) NOT NULL,
  PRIMARY KEY (id),
  CONSTRAINT fk_consent_participant FOREIGN KEY (participant_id) REFERENCES participant(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE action_log (
  id         CHAR(36) NOT NULL DEFAULT (UUID()),
  action     ENUM('login','session_created','participants_imported','result_validated','export','email_sent','accounting_change','test_grid_change') NOT NULL,
  detail     JSON NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  user_id    CHAR(36) NULL,
  PRIMARY KEY (id),
  KEY idx_action_log_created (created_at),
  CONSTRAINT fk_action_log_user FOREIGN KEY (user_id) REFERENCES app_user(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE app_setting (
  setting_key   VARCHAR(50) NOT NULL,
  value         TEXT NULL,
  updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  updated_by_id CHAR(36) NULL,
  PRIMARY KEY (setting_key),
  CONSTRAINT fk_app_setting_updated_by FOREIGN KEY (updated_by_id) REFERENCES app_user(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE contact_message (
  id           CHAR(36) NOT NULL DEFAULT (UUID()),
  subject      VARCHAR(150) NOT NULL,
  body         TEXT NOT NULL,
  sender_name  VARCHAR(200) NOT NULL,
  sender_email VARCHAR(150) NOT NULL,
  status       ENUM('new','handled') NOT NULL DEFAULT 'new',
  created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  handled_at   DATETIME NULL,
  sender_id    CHAR(36) NULL,
  PRIMARY KEY (id),
  KEY idx_contact_message_created (created_at),
  CONSTRAINT fk_contact_message_sender FOREIGN KEY (sender_id) REFERENCES app_user(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE session_group (
  session_id CHAR(36) NOT NULL,
  group_id   CHAR(36) NOT NULL,
  PRIMARY KEY (session_id, group_id),
  CONSTRAINT fk_session_group_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE,
  CONSTRAINT fk_session_group_group FOREIGN KEY (group_id) REFERENCES participant_group(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE session_entry_group (
  session_id CHAR(36) NOT NULL,
  group_id   CHAR(36) NOT NULL,
  PRIMARY KEY (session_id, group_id),
  CONSTRAINT fk_session_entry_group_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE,
  CONSTRAINT fk_session_entry_group_group FOREIGN KEY (group_id) REFERENCES participant_group(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE session_participant (
  session_id     CHAR(36) NOT NULL,
  participant_id CHAR(36) NOT NULL,
  PRIMARY KEY (session_id, participant_id),
  CONSTRAINT fk_session_participant_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE,
  CONSTRAINT fk_session_participant_participant FOREIGN KEY (participant_id) REFERENCES participant(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE session_entry_test (
  session_id CHAR(36) NOT NULL,
  test_id    CHAR(36) NOT NULL,
  PRIMARY KEY (session_id, test_id),
  CONSTRAINT fk_session_entry_test_session FOREIGN KEY (session_id) REFERENCES test_session(id) ON DELETE CASCADE,
  CONSTRAINT fk_session_entry_test_test FOREIGN KEY (test_id) REFERENCES physical_test(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE test_age_band (
  test_id       CHAR(36) NOT NULL,
  age_band_code VARCHAR(5) NOT NULL,
  PRIMARY KEY (test_id, age_band_code),
  CONSTRAINT fk_test_age_band_test FOREIGN KEY (test_id) REFERENCES physical_test(id) ON DELETE CASCADE,
  CONSTRAINT fk_test_age_band_age_band_code FOREIGN KEY (age_band_code) REFERENCES age_band(code) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
