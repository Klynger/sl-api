-- +goose Up
-- +goose StatementBegin
-- A timezone, here and in groups, is an IANA name such as Europe/Lisbon. It has
-- no default on purpose: whoever creates the row has to know it.
CREATE TABLE users
(
  id UUID PRIMARY KEY,
  user_name VARCHAR(255) NOT NULL,
  last_name VARCHAR(255) NOT NULL,
  username VARCHAR(50) NOT NULL,
  password TEXT NOT NULL,
  timezone TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP,
  CONSTRAINT users_username_unique UNIQUE (username)
);

CREATE INDEX idx_users_deleted_at ON users (deleted_at);

-- One row per login. The browser holds a random token and this table only its
-- hash, so a copy of the table cannot be used to log in as anyone.
--
-- Two deliberate differences from most tables: rows are really deleted, since a
-- session that was ended must be gone and not just marked, and times carry a
-- time zone, since expiry compares them with the current time.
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

CREATE TABLE groups
(
  id UUID PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  timezone TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP
);

CREATE INDEX idx_groups_deleted_at ON groups (deleted_at);

-- Searching by user_id alone uses the index behind unique_user_group, which
-- starts with that column. The same goes for group_id in invites and list_id in
-- list_items.
CREATE TABLE group_members
(
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL,
  group_id UUID NOT NULL,
  roles TEXT [] DEFAULT ARRAY['member']::TEXT [] NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP,
  CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_group FOREIGN KEY (group_id) REFERENCES groups (id) ON DELETE CASCADE,
  CONSTRAINT unique_user_group UNIQUE (user_id, group_id)
);

CREATE INDEX idx_group_members_group_id ON group_members (group_id);
CREATE INDEX idx_group_members_deleted_at ON group_members (deleted_at);

CREATE TABLE invites
(
  id UUID PRIMARY KEY,
  group_id UUID NOT NULL,
  sender_id UUID NOT NULL,
  invited_user_id UUID NOT NULL,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP,
  CONSTRAINT fk_group FOREIGN KEY (group_id) REFERENCES groups (id) ON DELETE CASCADE,
  CONSTRAINT fk_sender FOREIGN KEY (sender_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT fk_invited_user FOREIGN KEY (invited_user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT unique_invite UNIQUE (group_id, invited_user_id)
);

CREATE INDEX idx_invites_sender_id ON invites (sender_id);
CREATE INDEX idx_invites_invited_user_id ON invites (invited_user_id);

CREATE TABLE products
(
  id UUID PRIMARY KEY,
  product_name TEXT NOT NULL,
  description TEXT,
  predefined_unit VARCHAR(50),
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP
);

CREATE INDEX idx_products_deleted_at ON products (deleted_at);

CREATE TABLE lists
(
  id UUID PRIMARY KEY,
  group_id UUID NOT NULL,
  created_by UUID NOT NULL,
  name VARCHAR(255) NOT NULL,
  status TEXT NOT NULL DEFAULT 'planning',
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  deleted_at TIMESTAMP,
  CONSTRAINT fk_group FOREIGN KEY (group_id) REFERENCES groups (id) ON DELETE CASCADE,
  CONSTRAINT fk_created_by FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT lists_status_check CHECK (status IN ('planning', 'active', 'completed'))
);

CREATE INDEX idx_lists_group_id ON lists (group_id);
CREATE INDEX idx_lists_deleted_at ON lists (deleted_at);

-- An item only says "this product is on this list right now", and its history
-- has no value, so rows are really deleted here too. Adding a removed product
-- again inserts a new row.
--
-- A cancelled item is one the shopper gave up on but left on the list.
CREATE TABLE list_items
(
  id UUID PRIMARY KEY,
  list_id UUID NOT NULL,
  product_id UUID NOT NULL,
  added_by UUID NOT NULL,
  quantity INTEGER NOT NULL DEFAULT 1,
  unit VARCHAR(50),
  status TEXT NOT NULL DEFAULT 'pending',
  note TEXT,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  CONSTRAINT fk_list FOREIGN KEY (list_id) REFERENCES lists (id) ON DELETE CASCADE,
  CONSTRAINT fk_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE RESTRICT,
  CONSTRAINT fk_added_by FOREIGN KEY (added_by) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT unique_list_product UNIQUE (list_id, product_id),
  CONSTRAINT list_items_status_check CHECK (status IN ('pending', 'in_cart', 'purchased', 'cancelled')),
  CONSTRAINT list_items_quantity_check CHECK (quantity > 0)
);

CREATE INDEX idx_list_items_product_id ON list_items (product_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS list_items;
DROP TABLE IF EXISTS lists;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS group_members;
DROP TABLE IF EXISTS groups;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
