-- Migration: create_permissions_spektra_table
-- Created at: 2026-12-13 12:00:02

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE permissions_spektra (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    description TEXT,
    group_name VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index
CREATE INDEX idx_permissions_spektra_name ON permissions_spektra(name);
CREATE INDEX idx_permissions_spektra_group ON permissions_spektra(group_name);

-- Comment
COMMENT ON TABLE permissions_spektra IS 'Tabel permission SPEKTRA';
COMMENT ON COLUMN permissions_spektra.name IS 'Nama permission (slug): create_user, edit_ekskul, dll';
COMMENT ON COLUMN permissions_spektra.display_name IS 'Nama tampilan: Buat User, Edit Ekstrakurikuler';
COMMENT ON COLUMN permissions_spektra.group_name IS 'Grouping: users, ekstrakurikuler, dll';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS permissions_spektra CASCADE;
