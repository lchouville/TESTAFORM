-- TESTAFORM / BVAN -- database schema (MySQL / MariaDB)
-- Derived from the Notion page "AFLC -- Bibliotheque de donnees".
--
-- Scope: only the tables needed for authentication (login + roles) for now.
-- The rest of the model (sessions, tests, scoring grids, results, billing...)
-- will be added incrementally as the project progresses. The full target
-- schema is documented in database/bibliotheque-donnees.html and in the
-- Notion page "AFLC -- Bibliotheque de donnees".
--
-- Naming: table/column names are in English; the French functional domain
-- (CDC) is referenced in comments for traceability.
--
-- Compatibility: requires MySQL 8.0.13+ or MariaDB 10.5+ for DEFAULT (UUID())
-- on a non-generated column. On an older engine, drop the DEFAULT and
-- generate the UUID in the application layer before INSERT.

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ============================================================
-- ROLE -- separated from `user` so roles can be managed independently
-- (renamed, described) without touching the user table.
-- Seed values mirror the CDC roles (§5, §6.1, §6.2):
--   league_admin, delegate_user, participant, accountant_reader
-- ============================================================
CREATE TABLE role (
  id          CHAR(36)     NOT NULL DEFAULT (UUID()),
  name        VARCHAR(50)  NOT NULL,
  description VARCHAR(255) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_role_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- ORGANIZATION (CDC: STRUCTURE, §5.1, §5.2, §14)
-- Minimal version for auth: billing/plan-related fields will be added
-- with the accounting module.
-- ============================================================
CREATE TABLE organization (
  id            CHAR(36)     NOT NULL DEFAULT (UUID()),
  name          VARCHAR(150) NOT NULL,
  type          ENUM('club','company','school','local_authority','association','other') NULL,
  contact_name  VARCHAR(150) NULL,
  contact_email VARCHAR(150) NULL,
  phone         VARCHAR(30)  NULL,
  PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- APP_USER (CDC: UTILISATEUR, §5, §6.1, §6.2)
-- Named `app_user` rather than `user`, which is a reserved word in
-- MySQL/MariaDB.
-- ============================================================
CREATE TABLE app_user (
  id              CHAR(36)     NOT NULL DEFAULT (UUID()),
  last_name       VARCHAR(100) NOT NULL,
  first_name      VARCHAR(100) NOT NULL,
  email           VARCHAR(150) NOT NULL,
  password_hash   VARCHAR(255) NULL, -- NULL for participant accounts (§7.2, link/QR access)
  role_id         CHAR(36)     NOT NULL,
  organization_id CHAR(36)     NULL, -- nullable for the league admin
  is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
  permissions     JSON         NULL, -- §5.1 "attribuer des droits d'acces" -- granularity to be refined
  created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  last_login_at   DATETIME     NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_app_user_email (email),
  CONSTRAINT fk_app_user_role FOREIGN KEY (role_id) REFERENCES role(id) ON DELETE RESTRICT,
  CONSTRAINT fk_app_user_organization FOREIGN KEY (organization_id) REFERENCES organization(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- USER_SESSION -- login sessions (opaque token sent as an HttpOnly cookie)
-- Only the SHA-256 of the token is stored: a database leak does not give
-- usable session tokens. Deleting the row revokes the session (logout).
-- ============================================================
CREATE TABLE user_session (
  token_hash  CHAR(64)  NOT NULL,
  user_id     CHAR(36)  NOT NULL,
  created_at  DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at  DATETIME  NOT NULL,
  PRIMARY KEY (token_hash),
  KEY idx_user_session_user (user_id),
  KEY idx_user_session_expires (expires_at),
  CONSTRAINT fk_user_session_user FOREIGN KEY (user_id) REFERENCES app_user(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

SET FOREIGN_KEY_CHECKS = 1;
