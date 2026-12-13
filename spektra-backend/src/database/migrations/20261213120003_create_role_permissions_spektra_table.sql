-- Migration: create_role_permissions_table
-- Created at: 2026-12-13 12:00:03

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE role_permissions_spektra (
    id BIGSERIAL PRIMARY KEY,
    role_id BIGINT NOT NULL,
    permission_id BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_role_permissions_spektra_role 
        FOREIGN KEY (role_id) 
        REFERENCES roles_spektra(id) 
        ON DELETE CASCADE,
    
    CONSTRAINT fk_role_permissions_spektra_permission 
        FOREIGN KEY (permission_id) 
        REFERENCES permissions_spektra(id) 
        ON DELETE CASCADE,
    
    -- Unique constraint: satu role tidak bisa punya permission yang sama dua kali
    CONSTRAINT unique_role_permission_spektra 
        UNIQUE (role_id, permission_id)
);

-- Index untuk performa query
CREATE INDEX idx_role_permissions_spektra_role ON role_permissions_spektra(role_id);
CREATE INDEX idx_role_permissions_spektra_permission ON role_permissions_spektra(permission_id);

-- Comment
COMMENT ON TABLE role_permissions_spektra IS 'Pivot table: Role ↔ Permission (many-to-many)';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS role_permissions_spektra CASCADE;
