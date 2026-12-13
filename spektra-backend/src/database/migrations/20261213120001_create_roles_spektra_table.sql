-- Migration: create_roles_spektra_table
-- Created at: 2026-12-13 12:00:01

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE roles_spektra (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index
CREATE INDEX idx_roles_spektra_name ON roles_spektra(name);

-- Comment
COMMENT ON TABLE roles_spektra IS 'Tabel role SPEKTRA';
COMMENT ON COLUMN roles_spektra.name IS 'Nama role (slug): admin, teacher, student';
COMMENT ON COLUMN roles_spektra.display_name IS 'Nama tampilan: Administrator, Guru, Siswa';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS roles_spektra CASCADE;
