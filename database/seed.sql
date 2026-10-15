-- TESTAFORM / BVAN -- initial reference data
-- Run after schema.sql. Only data the application needs in every
-- environment lives here; fictitious demo data is in demo.sql.

-- Without this the init client reads the file as latin1 and stores
-- accented names (Équilibre, À développer) double-encoded.
SET NAMES utf8mb4;

-- ============================================================
-- ROLE -- one row per role used across the app (CDC §5, §6.1, §6.2)
-- ============================================================
INSERT INTO role (name, description) VALUES
  ('league_admin',       'Admin Ligue -- full rights on accounts, organizations, sessions, tests, scoring grids, billing'),
  ('delegate_user',      'Utilisateur delegue -- manages their own sessions, groups, participants and scores'),
  ('participant',        'Participant -- link/QR access, no classic account, may fill in their own data depending on session settings'),
  ('accountant_reader',  'Lecteur comptable -- read-only access to organizations, sessions and billing status, no access to tests/scores');

-- ============================================================
-- APP_SETTING -- default site settings, edited by the league admin on
-- the settings page (keys are fixed by backend/internal/settings).
-- ============================================================
INSERT INTO app_setting (setting_key, value) VALUES
  ('site_url',              'http://localhost:8080'),
  ('contact_email',         NULL),
  ('contact_phone',         NULL),
  ('contact_address',       NULL),
  ('footer_mention',        'Plateforme réservée aux comptes autorisés par Normandie Athlétisme.'),
  ('legal_notice',          NULL),
  ('club_finder_url',       'https://www.athle.fr/trouver-un-club/'),
  ('season_start',          '09-01'),
  ('data_retention_months', NULL);

-- The first league admin is created by the backend at startup
-- (ADMIN_EMAIL / ADMIN_PASSWORD, see backend/internal/auth/bootstrap.go):
-- MySQL cannot produce bcrypt hashes.

-- ============================================================
-- PHYSICAL_QUALITY -- qualities evaluated by the tests (CDC §8.1,
-- presentation concept 2021). Administrable, so this is a starting set.
-- ============================================================
INSERT INTO physical_quality (name, display_order) VALUES
  ('Endurance',    1),
  ('Force',        2),
  ('Vitesse',      3),
  ('Coordination', 4),
  ('Souplesse',    5),
  ('Équilibre',    6);

-- ============================================================
-- AGE_BAND -- the 5 official age bands of the test battery (CDC §8.2)
-- ============================================================
INSERT INTO age_band (code, age_min, age_max) VALUES
  ('6-10',   6,   10),
  ('11-18', 11,   18),
  ('19-39', 19,   39),
  ('40-65', 40,   65),
  ('65+',   66, NULL);

-- ============================================================
-- AGE_DISPLAY_LABEL -- club categories, display only (never used to pick
-- a scoring grid). Each label stays inside one age band.
-- ============================================================
INSERT INTO age_display_label (label, age_min, age_max, age_band_code) VALUES
  ('U14', 12, 13, '11-18'),
  ('U16', 14, 15, '11-18'),
  ('U18', 16, 17, '11-18');

-- ============================================================
-- LEVEL -- the 4 levels of the current result sheet (BVAN_GASSAMA.pdf).
-- badge = Badge tone used by the frontend.
-- ============================================================
INSERT INTO level (level_order, label, badge, color) VALUES
  (1, 'Bougez votre santé', 'red',  '#db1d25'),
  (2, 'À développer',       'gold', '#eebe2c'),
  (3, 'Entretenir',         'blue', '#66b4fa'),
  (4, 'À maintenir',        'navy', '#192996');
