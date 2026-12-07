-- TESTAFORM / BVAN -- FICTITIOUS demo data, for local development only.
-- Run after schema.sql and seed.sql. Remove the demo.sql line from
-- database/Dockerfile before any real deployment.
--
-- Demo accounts, one per role that can log in (password for all: Main2026, the
-- default ADMIN_PASSWORD of .env.example) :
--   marc.lefebvre@ligue.example       league_admin
--   sophie.martin@acrouen.example     delegate_user      (AC Rouen)
--   julien.roux@college-moulin.example delegate_user     (Collège Jean Moulin)
--   claire.petit@ligue.example        accountant_reader
-- The league admin from ADMIN_EMAIL / ADMIN_PASSWORD in .env is created
-- as well. Participants have no account (link/QR access, CDC §7.2).
--
-- Test descriptions follow the 2021 concept deck; thresholds are invented
-- until the Ligue sends the "Cahier des charges tests physiques".

SET NAMES utf8mb4;

-- ============================================================
-- ORGANIZATION + users
-- ============================================================
INSERT INTO organization (name, type, contact_name, contact_email, phone) VALUES
  ('AC Rouen',            'club',   'Sophie Martin', 'sophie.martin@acrouen.example',      '02 35 00 00 01'),
  ('Collège Jean Moulin', 'school', 'Julien Roux',   'julien.roux@college-moulin.example', '02 35 00 00 02');

INSERT INTO app_user (last_name, first_name, email, password_hash, role_id, organization_id)
SELECT v.last_name, v.first_name, v.email,
       '$2a$10$7p9CPThf6OVdZrgKfRCf9Oc6esJhHcdfvvLDH7Z.UnvsOEPTXqB36',
       r.id, o.id
FROM (VALUES
  ROW('Lefebvre', 'Marc', 'marc.lefebvre@ligue.example',        'league_admin',      NULL),
  ROW('Martin', 'Sophie', 'sophie.martin@acrouen.example',      'delegate_user',     'AC Rouen'),
  ROW('Roux',   'Julien', 'julien.roux@college-moulin.example', 'delegate_user',     'Collège Jean Moulin'),
  ROW('Petit',  'Claire', 'claire.petit@ligue.example',         'accountant_reader', NULL)
) AS v(last_name, first_name, email, role, org)
JOIN role r ON r.name = v.role
LEFT JOIN organization o ON o.name = v.org;

-- ============================================================
-- PHYSICAL_TEST -- 8 representative tests (S4 scope), one line per
-- protocol step / instruction (the frontend splits on line breaks)
-- ============================================================
INSERT INTO physical_test (name, description, instructions, equipment, unit, direction, physical_quality_id)
SELECT v.name, v.description, v.instructions, v.equipment, v.unit, v.direction, q.id
FROM (VALUES
  ROW('Course navette',
      'Le participant court entre deux lignes espacées de 20 m au rythme d''un signal sonore.\nLe rythme s''accélère à chaque palier.\nLe test s''arrête quand le participant manque deux signaux consécutifs.\nOn relève la distance totale parcourue.',
      'Échauffement de 5 minutes avant le test.\nLe pied doit toucher la ligne à chaque aller-retour.',
      'Bande sonore, plots, décamètre', 'm', 'higher_is_better', 'Endurance'),
  ROW('Course rapide 30 m',
      'Départ debout, pied avant derrière la ligne.\nLe participant court 30 m le plus vite possible.\nDeux essais, on garde le meilleur temps.',
      'Ne pas ralentir avant la ligne d''arrivée.\nRécupération complète entre les deux essais.',
      'Chronomètre, plots, décamètre', 'sec', 'lower_is_better', 'Vitesse'),
  ROW('Saut sans élan',
      'Pieds joints derrière la ligne, le participant saute le plus loin possible.\nLa mesure se fait au talon le plus proche de la ligne.\nDeux essais, on garde le meilleur.',
      'Réception sur les deux pieds sans poser les mains.',
      'Décamètre, surface antidérapante', 'cm', 'higher_is_better', 'Force'),
  ROW('Détente verticale',
      'Le participant marque sa hauteur bras tendu contre le mur.\nIl saute pieds joints et marque le point le plus haut.\nOn mesure l''écart entre les deux marques.',
      'Pas d''élan ni de pas préalable.',
      'Toise murale, craie', 'cm', 'higher_is_better', 'Force'),
  ROW('Flexion du tronc',
      'Assis jambes tendues, pieds contre la boîte.\nLe participant pousse le curseur le plus loin possible, sans à-coup.\nOn relève la distance par rapport aux pieds.',
      'Les genoux restent tendus.\nTenir la position 2 secondes.',
      'Boîte de flexion', 'cm', 'higher_is_better', 'Souplesse'),
  ROW('Flamingo',
      'Le participant tient en équilibre sur un pied sur la poutre.\nOn compte le nombre de pertes d''équilibre en 60 secondes.',
      'Le chronomètre s''arrête à chaque chute et repart à la reprise.',
      'Poutre d''équilibre, chronomètre', 'nbre', 'lower_is_better', 'Équilibre'),
  ROW('Pompes',
      'Le participant se place en position de planche, mains à plat au sol, écartées à la largeur des épaules.\nLe corps doit rester aligné de la tête aux talons, sans cambrure ni bassin relevé.\nLe participant descend jusqu''à ce que les coudes forment un angle de 90°, puis remonte en tendant complètement les bras.\nChaque répétition valide est comptabilisée par l''évaluateur pendant une durée de 60 secondes.\nLe test s''arrête si la forme n''est plus respectée sur deux répétitions consécutives.',
      'Échauffement des épaules et des poignets recommandé avant le test.\nLe dos et le bassin doivent rester alignés durant tout le mouvement.\nUne répétition incomplète ou mal exécutée n''est pas comptabilisée.\nLe test peut être interrompu à tout moment à la demande du participant.',
      'Tapis de sol', 'nbre', 'higher_is_better', 'Force'),
  ROW('Debout-assis',
      'Assis sur une chaise, bras croisés sur la poitrine.\nLe participant se lève complètement puis se rassoit, le plus de fois possible en 30 secondes.',
      'Le dos touche le dossier à chaque retour en position assise.',
      'Chaise sans accoudoirs, chronomètre', 'nbre', 'higher_is_better', 'Force')
) AS v(name, description, instructions, equipment, unit, direction, quality)
JOIN physical_quality q ON q.name = v.quality;

INSERT INTO test_age_band (test_id, age_band_code)
SELECT id, '11-18' FROM physical_test;

-- ============================================================
-- SCORING_GRID -- band 11-18, both sexes, the 4 levels.
-- Level 1 is the floor (every performance reaches it).
-- ============================================================
INSERT INTO scoring_grid (test_id, age_band_code, sex, level_id, comparator, threshold)
SELECT t.id, '11-18', v.sex, l.id, v.comparator, v.threshold
FROM (VALUES
  ROW('Course navette', 'M', 1, '>=', 0.00),
  ROW('Course navette', 'M', 2, '>=', 800.00),
  ROW('Course navette', 'M', 3, '>=', 1200.00),
  ROW('Course navette', 'M', 4, '>=', 1600.00),
  ROW('Course navette', 'F', 1, '>=', 0.00),
  ROW('Course navette', 'F', 2, '>=', 700.00),
  ROW('Course navette', 'F', 3, '>=', 1000.00),
  ROW('Course navette', 'F', 4, '>=', 1400.00),
  ROW('Course rapide 30 m', 'M', 1, '<=', 99.00),
  ROW('Course rapide 30 m', 'M', 2, '<=', 6.00),
  ROW('Course rapide 30 m', 'M', 3, '<=', 5.40),
  ROW('Course rapide 30 m', 'M', 4, '<=', 4.90),
  ROW('Course rapide 30 m', 'F', 1, '<=', 99.00),
  ROW('Course rapide 30 m', 'F', 2, '<=', 6.40),
  ROW('Course rapide 30 m', 'F', 3, '<=', 5.80),
  ROW('Course rapide 30 m', 'F', 4, '<=', 5.30),
  ROW('Saut sans élan', 'M', 1, '>=', 0.00),
  ROW('Saut sans élan', 'M', 2, '>=', 150.00),
  ROW('Saut sans élan', 'M', 3, '>=', 180.00),
  ROW('Saut sans élan', 'M', 4, '>=', 210.00),
  ROW('Saut sans élan', 'F', 1, '>=', 0.00),
  ROW('Saut sans élan', 'F', 2, '>=', 140.00),
  ROW('Saut sans élan', 'F', 3, '>=', 165.00),
  ROW('Saut sans élan', 'F', 4, '>=', 190.00),
  ROW('Détente verticale', 'M', 1, '>=', 0.00),
  ROW('Détente verticale', 'M', 2, '>=', 25.00),
  ROW('Détente verticale', 'M', 3, '>=', 35.00),
  ROW('Détente verticale', 'M', 4, '>=', 45.00),
  ROW('Détente verticale', 'F', 1, '>=', 0.00),
  ROW('Détente verticale', 'F', 2, '>=', 22.00),
  ROW('Détente verticale', 'F', 3, '>=', 30.00),
  ROW('Détente verticale', 'F', 4, '>=', 38.00),
  ROW('Flexion du tronc', 'M', 1, '>=', -50.00),
  ROW('Flexion du tronc', 'M', 2, '>=', 0.00),
  ROW('Flexion du tronc', 'M', 3, '>=', 6.00),
  ROW('Flexion du tronc', 'M', 4, '>=', 12.00),
  ROW('Flexion du tronc', 'F', 1, '>=', -50.00),
  ROW('Flexion du tronc', 'F', 2, '>=', 3.00),
  ROW('Flexion du tronc', 'F', 3, '>=', 9.00),
  ROW('Flexion du tronc', 'F', 4, '>=', 15.00),
  ROW('Flamingo', 'M', 1, '<=', 99.00),
  ROW('Flamingo', 'M', 2, '<=', 10.00),
  ROW('Flamingo', 'M', 3, '<=', 6.00),
  ROW('Flamingo', 'M', 4, '<=', 2.00),
  ROW('Flamingo', 'F', 1, '<=', 99.00),
  ROW('Flamingo', 'F', 2, '<=', 10.00),
  ROW('Flamingo', 'F', 3, '<=', 6.00),
  ROW('Flamingo', 'F', 4, '<=', 2.00),
  ROW('Pompes', 'M', 1, '>=', 0.00),
  ROW('Pompes', 'M', 2, '>=', 15.00),
  ROW('Pompes', 'M', 3, '>=', 20.00),
  ROW('Pompes', 'M', 4, '>=', 25.00),
  ROW('Pompes', 'F', 1, '>=', 0.00),
  ROW('Pompes', 'F', 2, '>=', 10.00),
  ROW('Pompes', 'F', 3, '>=', 15.00),
  ROW('Pompes', 'F', 4, '>=', 20.00),
  ROW('Debout-assis', 'M', 1, '>=', 0.00),
  ROW('Debout-assis', 'M', 2, '>=', 15.00),
  ROW('Debout-assis', 'M', 3, '>=', 20.00),
  ROW('Debout-assis', 'M', 4, '>=', 25.00),
  ROW('Debout-assis', 'F', 1, '>=', 0.00),
  ROW('Debout-assis', 'F', 2, '>=', 14.00),
  ROW('Debout-assis', 'F', 3, '>=', 18.00),
  ROW('Debout-assis', 'F', 4, '>=', 22.00)
) AS v(test, sex, level_order, comparator, threshold)
JOIN physical_test t ON t.name = v.test
JOIN level l ON l.level_order = v.level_order;

-- ============================================================
-- TEST_SESSION
-- ============================================================
INSERT INTO test_session (name, session_date, location, category, status, organization_id)
SELECT v.name, v.session_date, v.location, v.category, v.status, o.id
FROM (VALUES
  ROW('Détection U14',              '2026-09-12', 'Stade Mermoz, Rouen',  'event',     'closed',      'AC Rouen'),
  ROW('Suivi mi-saison',            '2026-08-28', 'Stade Mermoz, Rouen',  'group',     'closed',      'AC Rouen'),
  ROW('Bilan de mi-saison — hiver', '2026-10-10', 'Gymnase Lenglen',      'group',     'in_progress', 'AC Rouen'),
  ROW('Bilan de rentrée',           '2026-10-24', 'Stade Mermoz, Rouen',  'group',     'draft',       'AC Rouen'),
  ROW('Classe de 5e B',             '2026-10-02', 'Collège Jean Moulin',  'education', 'in_progress', 'Collège Jean Moulin')
) AS v(name, session_date, location, category, status, org)
JOIN organization o ON o.name = v.org;

-- ============================================================
-- PARTICIPANT -- access_token_hash: random placeholder (the real token
-- is generated when the link/QR is issued)
-- ============================================================
-- Demo participations (person, session), reused below for the participants,
-- their participation and their results.
CREATE TEMPORARY TABLE demo_person (
  last_name VARCHAR(100), first_name VARCHAR(100), birth_date DATE, sex CHAR(1),
  height_cm DECIMAL(5,1), weight_kg DECIMAL(5,1), is_licensed BOOLEAN, session VARCHAR(150)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
INSERT INTO demo_person VALUES
  ('Bertrand', 'Léo',    '2013-03-14', 'M', 152.0, 41.5, TRUE,  'Détection U14'),
  ('Lefèvre',  'Hugo',   '2013-07-02', 'M', 149.5, 39.0, TRUE,  'Détection U14'),
  ('Dubois',   'Lina',   '2013-11-21', 'F', 150.0, 40.0, TRUE,  'Détection U14'),
  ('Gauthier', 'Inès',   '2011-05-09', 'F', 161.0, 50.5, TRUE,  'Suivi mi-saison'),
  ('Girard',   'Manon',  '2011-01-30', 'F', 158.5, 48.0, TRUE,  'Suivi mi-saison'),
  ('Roche',    'Adam',   '2011-08-17', 'M', 166.0, 55.0, TRUE,  'Suivi mi-saison'),
  ('Fontaine', 'Jade',   '2012-02-25', 'F', 155.0, 44.0, TRUE,  'Bilan de mi-saison — hiver'),
  ('Mercier',  'Noah',   '2012-06-11', 'M', 157.0, 46.5, TRUE,  'Bilan de mi-saison — hiver'),
  ('Simon',    'Nathan', '2013-04-03', 'M', 151.0, 42.0, TRUE,  'Bilan de rentrée'),
  ('Marchand', 'Chloé',  '2011-09-19', 'F', 160.0, 49.0, TRUE,  'Bilan de rentrée'),
  ('Morel',    'Théo',   '2013-12-08', 'M', 148.0, 38.5, TRUE,  'Bilan de rentrée'),
  ('Blanc',    'Emma',   '2013-10-05', 'F', 150.5, 40.5, FALSE, 'Classe de 5e B'),
  ('Garnier',  'Lucas',  '2013-06-22', 'M', 153.0, 43.0, FALSE, 'Classe de 5e B')
;

-- One participant per person, in the structure of their session.
INSERT INTO participant (last_name, first_name, birth_date, sex, height_cm, weight_kg, is_licensed, sport,
                         access_token_hash, entry_source, organization_id)
SELECT d.last_name, d.first_name, d.birth_date, d.sex, d.height_cm, d.weight_kg, d.is_licensed, 'Athlétisme',
       SHA2(UUID(), 256), 'manual', s.organization_id
FROM demo_person d
JOIN test_session s ON s.name = d.session;

INSERT INTO session_participant (session_id, participant_id)
SELECT s.id, p.id
FROM demo_person d
JOIN test_session s ON s.name = d.session
JOIN participant p ON p.last_name = d.last_name AND p.first_name = d.first_name AND p.birth_date = d.birth_date;

-- Demo only: fixed token for one tested participant so the public page
-- #/p/demo-participant-token can be opened right after ./start.sh.
UPDATE participant SET access_token_hash = SHA2('demo-participant-token', 256)
WHERE last_name = 'Bertrand';

-- ============================================================
-- RESULT -- participants of the closed sessions are tested; one
-- participant of the in-progress session has partial results.
-- level_id stays NULL until the scoring engine exists (S3-S4).
-- ============================================================
INSERT INTO result (participant_id, test_id, session_id, performance, status, entered_by, validated_at)
SELECT p.id, t.id, s.id, v.performance, 'validated', 'staff', s.session_date
FROM (VALUES
  ROW('Léo',   'Bertrand', 'Course navette',     1240.00),
  ROW('Léo',   'Bertrand', 'Course rapide 30 m',    5.30),
  ROW('Léo',   'Bertrand', 'Pompes',               21.00),
  ROW('Hugo',  'Lefèvre',  'Course navette',     1060.00),
  ROW('Hugo',  'Lefèvre',  'Course rapide 30 m',    5.70),
  ROW('Hugo',  'Lefèvre',  'Pompes',               16.00),
  ROW('Lina',  'Dubois',   'Course navette',      980.00),
  ROW('Lina',  'Dubois',   'Flexion du tronc',     11.00),
  ROW('Lina',  'Dubois',   'Pompes',               14.00),
  ROW('Inès',  'Gauthier', 'Saut sans élan',      172.00),
  ROW('Inès',  'Gauthier', 'Flamingo',              4.00),
  ROW('Manon', 'Girard',   'Saut sans élan',      158.00),
  ROW('Manon', 'Girard',   'Flamingo',              7.00),
  ROW('Adam',  'Roche',    'Saut sans élan',      195.00),
  ROW('Adam',  'Roche',    'Flamingo',              3.00),
  ROW('Jade',  'Fontaine', 'Détente verticale',    31.00)
) AS v(first_name, last_name, test, performance)
JOIN demo_person d ON d.first_name = v.first_name AND d.last_name = v.last_name
JOIN participant p ON p.first_name = d.first_name AND p.last_name = d.last_name
JOIN test_session s ON s.name = d.session
JOIN physical_test t ON t.name = v.test;

-- ============================================================
-- HISTORY -- two earlier sessions where three participants were already
-- tested (same name and birth date as in "Détection U14"), so the
-- participant evolution charts have curves to draw.
-- ============================================================
INSERT INTO test_session (name, session_date, location, category, status, organization_id)
SELECT v.name, v.session_date, 'Stade Mermoz, Rouen', 'event', 'closed', o.id
FROM (VALUES
  ROW('Détection U14 — printemps', '2026-03-14'),
  ROW('Détection U14 — été',       '2026-06-13')
) AS v(name, session_date)
JOIN organization o ON o.name = 'AC Rouen';

-- The three participants take part in the earlier sessions too.
INSERT INTO session_participant (session_id, participant_id)
SELECT s.id, p.id
FROM test_session s
JOIN participant p ON p.last_name IN ('Bertrand', 'Lefèvre', 'Dubois')
WHERE s.name IN ('Détection U14 — printemps', 'Détection U14 — été');

INSERT INTO result (participant_id, test_id, session_id, performance, status, entered_by, validated_at)
SELECT p.id, t.id, s.id, v.performance, 'validated', 'staff', s.session_date
FROM (VALUES
  ROW('Détection U14 — printemps', 'Bertrand', 'Course navette',     1010.00),
  ROW('Détection U14 — été',       'Bertrand', 'Course navette',     1130.00),
  ROW('Détection U14 — printemps', 'Bertrand', 'Course rapide 30 m',    5.80),
  ROW('Détection U14 — été',       'Bertrand', 'Course rapide 30 m',    5.55),
  ROW('Détection U14 — printemps', 'Bertrand', 'Pompes',               15.00),
  ROW('Détection U14 — été',       'Bertrand', 'Pompes',               18.00),
  ROW('Détection U14 — printemps', 'Lefèvre',  'Course navette',      940.00),
  ROW('Détection U14 — été',       'Lefèvre',  'Course navette',     1000.00),
  ROW('Détection U14 — printemps', 'Dubois',   'Course navette',      900.00),
  ROW('Détection U14 — été',       'Dubois',   'Course navette',      950.00)
) AS v(session, last_name, test, performance)
JOIN test_session s ON s.name = v.session
JOIN participant p ON p.last_name = v.last_name
JOIN physical_test t ON t.name = v.test;

-- ============================================================
-- GROUPS -- reusable per structure, assigned to one or more sessions;
-- their members take part in those sessions.
-- ============================================================
INSERT INTO participant_group (name, organization_id)
SELECT v.name, o.id
FROM (VALUES ROW('U14 Rouen', 'AC Rouen'), ROW('5e B', 'Collège Jean Moulin')) AS v(name, org)
JOIN organization o ON o.name = v.org;

UPDATE participant p
JOIN participant_group g ON (g.name = 'U14 Rouen' AND p.last_name IN ('Bertrand', 'Lefèvre', 'Dubois'))
                         OR (g.name = '5e B' AND p.last_name IN ('Blanc', 'Garnier'))
SET p.group_id = g.id;

INSERT INTO session_group (session_id, group_id)
SELECT s.id, g.id
FROM (VALUES
  ROW('Détection U14', 'U14 Rouen'), ROW('Détection U14 — printemps', 'U14 Rouen'),
  ROW('Détection U14 — été', 'U14 Rouen'), ROW('Classe de 5e B', '5e B')
) AS v(session, grp)
JOIN test_session s ON s.name = v.session
JOIN participant_group g ON g.name = v.grp;

-- ============================================================
-- TESTS CHOSEN FOR EACH SESSION (entry sheet columns)
-- ============================================================
INSERT IGNORE INTO session_entry_test (session_id, test_id)
SELECT DISTINCT session_id, test_id FROM result;

INSERT IGNORE INTO session_entry_test (session_id, test_id)
SELECT s.id, t.id
FROM test_session s
JOIN physical_test t ON t.name IN ('Course navette', 'Pompes')
WHERE s.name IN ('Bilan de rentrée', 'Bilan de mi-saison — hiver', 'Suivi mi-saison');
