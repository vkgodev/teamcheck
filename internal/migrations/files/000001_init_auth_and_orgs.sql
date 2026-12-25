-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE companies (
                           id         UUID PRIMARY KEY,
                           name       TEXT NOT NULL,
                           logo_path  TEXT NOT NULL DEFAULT '',
                           is_active  BOOLEAN NOT NULL DEFAULT TRUE,
                           created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                           updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                           deleted_at TIMESTAMPTZ
);

CREATE TABLE departments (
                             id         UUID PRIMARY KEY,
                             company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
                             name       TEXT NOT NULL,
                             created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_departments_company_name_active
    ON departments (company_id, LOWER(name))
    WHERE deleted_at IS NULL;
CREATE INDEX idx_departments_company_id
    ON departments (company_id)
    WHERE deleted_at IS NULL;

CREATE TABLE users (
                       id               UUID PRIMARY KEY,
                       company_id       UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
                       department_id    UUID REFERENCES departments(id) ON DELETE SET NULL,
                       first_name       TEXT NOT NULL,
                       last_name        TEXT NOT NULL,
                       email            TEXT NOT NULL,
                       phone            TEXT NOT NULL DEFAULT '',
                       password_hash    TEXT NOT NULL,
                       is_active        BOOLEAN NOT NULL DEFAULT TRUE,
                       is_admin         BOOLEAN NOT NULL DEFAULT FALSE,
                       is_company_admin BOOLEAN NOT NULL DEFAULT FALSE,
                       created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       deleted_at       TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_users_email_lower
    ON users (LOWER(email))
    WHERE deleted_at IS NULL;
CREATE INDEX idx_users_company_id
    ON users (company_id)
    WHERE deleted_at IS NULL;

CREATE TABLE registration_requests (
                                       id                      UUID PRIMARY KEY,
                                       company_name            TEXT NOT NULL,
                                       first_name              TEXT NOT NULL,
                                       last_name               TEXT NOT NULL,
                                       email                   TEXT NOT NULL,
                                       password_hash           TEXT NOT NULL,
                                       token_hash              TEXT NOT NULL,
                                       code_hash               TEXT NOT NULL,
                                       verification_expires_at TIMESTAMPTZ NOT NULL,
                                       is_verified             BOOLEAN NOT NULL DEFAULT FALSE,
                                       verified_at             TIMESTAMPTZ,
                                       created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_registration_requests_email_lower
    ON registration_requests (LOWER(email));
CREATE INDEX idx_registration_requests_expires_at
    ON registration_requests (verification_expires_at)
    WHERE is_verified = FALSE;

CREATE TABLE registration_activation_attempts (
                                                  id              UUID PRIMARY KEY,
                                                  registration_id UUID NOT NULL REFERENCES registration_requests(id) ON DELETE CASCADE,
                                                  ip_address      INET,
                                                  user_agent      TEXT NOT NULL DEFAULT '',
                                                  success         BOOLEAN NOT NULL,
                                                  failure_reason  TEXT NOT NULL DEFAULT '',
                                                  attempted_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reg_attempts_reg_id_time
    ON registration_activation_attempts (registration_id, attempted_at DESC);

CREATE TABLE sessions (
                          id                 UUID PRIMARY KEY,
                          user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                          refresh_token_hash TEXT NOT NULL UNIQUE,
                          user_agent         TEXT NOT NULL DEFAULT '',
                          ip_address         INET,
                          expires_at         TIMESTAMPTZ NOT NULL,
                          last_used_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                          revoked_at         TIMESTAMPTZ,
                          created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_user_id_active
    ON sessions (user_id)
    WHERE revoked_at IS NULL;
CREATE INDEX idx_sessions_expires_at
    ON sessions (expires_at)
    WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS registration_activation_attempts;
DROP TABLE IF EXISTS registration_requests;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS departments;
DROP TABLE IF EXISTS companies;