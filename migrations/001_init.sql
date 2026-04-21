-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- departments
CREATE TABLE departments (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name        VARCHAR(100) NOT NULL UNIQUE,
  code        VARCHAR(20) NOT NULL UNIQUE,
  description TEXT,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- users
CREATE TABLE users (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  employee_code VARCHAR(20) NOT NULL UNIQUE,
  full_name     VARCHAR(100) NOT NULL,
  email         VARCHAR(150) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  department_id UUID NOT NULL REFERENCES departments(id),
  role          VARCHAR(20) NOT NULL CHECK (role IN ('employee','admin','hr')) DEFAULT 'employee',
  is_active     BOOLEAN NOT NULL DEFAULT TRUE,
  avatar_url    TEXT,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- exceptions
CREATE TABLE exceptions (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id        UUID NOT NULL REFERENCES users(id),
  exception_date DATE NOT NULL,
  type           VARCHAR(30) NOT NULL CHECK (type IN ('sick_leave','annual_leave','late_approved','other')),
  reason         TEXT NOT NULL,
  status         VARCHAR(20) NOT NULL CHECK (status IN ('pending','approved','rejected')) DEFAULT 'pending',
  reviewed_by    UUID REFERENCES users(id),
  reviewed_at    TIMESTAMPTZ,
  review_note    TEXT,
  attachment_url TEXT,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- reports
CREATE TABLE reports (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  report_date     DATE NOT NULL,
  submitted_at    TIMESTAMPTZ NOT NULL,
  status          VARCHAR(20) NOT NULL CHECK (status IN ('on_time','late','exempt')),
  yesterday_tasks JSONB NOT NULL,
  today_plan      TEXT NOT NULL,
  blockers        TEXT,
  exception_id    UUID REFERENCES exceptions(id),
  ip_address      INET,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id, report_date)
);

-- penalties
CREATE TABLE penalties (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  report_id    UUID NOT NULL REFERENCES reports(id),
  amount       NUMERIC(12,0) NOT NULL DEFAULT 50000,
  penalty_date DATE NOT NULL,
  reason       VARCHAR(200) DEFAULT 'Nộp báo cáo muộn',
  is_waived    BOOLEAN NOT NULL DEFAULT FALSE,
  waived_by    UUID REFERENCES users(id),
  waived_at    TIMESTAMPTZ,
  waived_note  TEXT,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- refresh_tokens
CREATE TABLE refresh_tokens (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash   VARCHAR(255) NOT NULL UNIQUE,
  expires_at   TIMESTAMPTZ NOT NULL,
  is_revoked   BOOLEAN NOT NULL DEFAULT FALSE,
  user_agent   TEXT,
  ip_address   INET,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- audit_logs
CREATE TABLE audit_logs (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  actor_id    UUID NOT NULL REFERENCES users(id),
  action      VARCHAR(50) NOT NULL,
  target_type VARCHAR(50),
  target_id   UUID,
  old_value   JSONB,
  new_value   JSONB,
  ip_address  INET,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_reports_user_date     ON reports(user_id, report_date DESC);
CREATE INDEX idx_reports_date          ON reports(report_date DESC);
CREATE INDEX idx_reports_status        ON reports(status);
CREATE INDEX idx_penalties_user        ON penalties(user_id, penalty_date DESC);
CREATE INDEX idx_penalties_date        ON penalties(penalty_date DESC);
CREATE INDEX idx_exceptions_user_date  ON exceptions(user_id, exception_date);
CREATE INDEX idx_exceptions_status     ON exceptions(status);
CREATE INDEX idx_audit_logs_actor      ON audit_logs(actor_id, created_at DESC);

-- Auto-update updated_at trigger
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_timestamp_departments
  BEFORE UPDATE ON departments FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_users
  BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_exceptions
  BEFORE UPDATE ON exceptions FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_reports
  BEFORE UPDATE ON reports FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_penalties
  BEFORE UPDATE ON penalties FOR EACH ROW EXECUTE FUNCTION trigger_set_timestamp();
