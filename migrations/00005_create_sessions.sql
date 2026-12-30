-- +goose Up
-- +goose StatementBegin
-- One row per login. The browser holds a random token and this table only its
-- hash, so a copy of the table cannot be used to log in as anyone.
--
-- Two deliberate differences from the other tables: rows are really deleted,
-- since a session that was ended must be gone and not just marked, and times
-- carry a time zone, since expiry compares them with the current time.
CREATE TABLE sessions
(
  id UUID PRIMARY KEY,
  token_hash TEXT NOT NULL,
  user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT unique_token_hash UNIQUE (token_hash)
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS sessions;
-- +goose StatementEnd
