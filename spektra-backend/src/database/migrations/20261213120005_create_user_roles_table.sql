-- Migration: create_user_roles_table
-- Created at: 2026-12-13 12:00:05

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE user_roles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_user_roles_user 
        FOREIGN KEY (user_id) 
        REFERENCES users_spektra(id) 
        ON DELETE CASCADE,
    
    CONSTRAINT fk_user_roles_role 
        FOREIGN KEY (role_id) 
        REFERENCES roles_spektra(id) 
        ON DELETE CASCADE,
    
    -- Unique constraint: satu user tidak bisa punya role yang sama dua kali
    CONSTRAINT unique_user_role 
        UNIQUE (user_id, role_id)
);

-- Index untuk performa query
CREATE INDEX idx_user_roles_user ON user_roles(user_id);
CREATE INDEX idx_user_roles_role ON user_roles(role_id);

-- Comment
COMMENT ON TABLE user_roles IS 'Pivot table: User ↔ Role (many-to-many)';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS user_roles CASCADE;
