-- +goose Up
CREATE TABLE IF NOT EXISTS connections (
  id VARCHAR(64) PRIMARY KEY,
  provider_key VARCHAR(64) NOT NULL,
  name VARCHAR(255) NOT NULL,
  credentials JSONB NOT NULL DEFAULT '{}',
  status VARCHAR(32) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  last_verified_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS schedules (
  id VARCHAR(64) PRIMARY KEY,
  user_id VARCHAR(64) NOT NULL,
  name VARCHAR(255) NOT NULL,
  type VARCHAR(64) NOT NULL,
  status VARCHAR(32) NOT NULL,
  timezone VARCHAR(64) NOT NULL,
  trigger JSONB NOT NULL DEFAULT '{}',
  rules JSONB NOT NULL DEFAULT '{}',
  connection_id VARCHAR(64),
  payload JSONB NOT NULL DEFAULT '{}',
  next_run_at TIMESTAMPTZ,
  last_run_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS executions (
  id VARCHAR(64) PRIMARY KEY,
  schedule_id VARCHAR(64) NOT NULL,
  user_id VARCHAR(64) NOT NULL,
  run_at TIMESTAMPTZ NOT NULL,
  attempt_count INT NOT NULL DEFAULT 0,
  status VARCHAR(32) NOT NULL,
  idempotency_key VARCHAR(128) NOT NULL,
  provider_key VARCHAR(64),
  provider_reference VARCHAR(128),
  amount_ngn INT,
  request_snapshot JSONB,
  response_snapshot JSONB,
  error_code VARCHAR(64),
  error_message VARCHAR(255),
  started_at TIMESTAMPTZ,
  finished_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_executions_schedule_id ON executions (schedule_id);

-- +goose Down
DROP INDEX IF EXISTS idx_executions_schedule_id;
DROP TABLE IF EXISTS executions;
DROP TABLE IF EXISTS schedules;
DROP TABLE IF EXISTS connections;
