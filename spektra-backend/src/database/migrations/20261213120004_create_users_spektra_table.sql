-- Migration: create_users_spektra_table
-- Created at: 2026-12-13 12:00:04

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE users_spektra (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Index
CREATE INDEX idx_users_spektra_username ON users_spektra(username);
CREATE INDEX idx_users_spektra_deleted_at ON users_spektra(deleted_at);

-- Comment
COMMENT ON TABLE users_spektra IS 'Tabel user SPEKTRA';
COMMENT ON COLUMN users_spektra.username IS 'Username untuk login (unique)';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS users_spektra CASCADE;
