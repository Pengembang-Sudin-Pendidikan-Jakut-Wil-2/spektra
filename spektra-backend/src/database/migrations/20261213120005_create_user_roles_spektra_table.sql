-- Migration: create_user_roles_table
-- Created at: 2026-12-13 12:00:05

-- ============================================
-- UP Migration
-- ============================================

CREATE TABLE user_roles_spektra (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign keys
    CONSTRAINT fk_user_roles_spektra_user 
        FOREIGN KEY (user_id) 
        REFERENCES users_spektra(id) 
        ON DELETE CASCADE,
    
    CONSTRAINT fk_user_roles_spektra_role 
        FOREIGN KEY (role_id) 
        REFERENCES roles_spektra(id) 
        ON DELETE CASCADE,
    
    -- Unique constraint: satu user tidak bisa punya role yang sama dua kali
    CONSTRAINT unique_user_role_spektra 
        UNIQUE (user_id, role_id)
);

-- Index untuk performa query
CREATE INDEX idx_user_roles_spektra_user ON user_roles_spektra(user_id);
CREATE INDEX idx_user_roles_spektra_role ON user_roles_spektra(role_id);

-- Comment
COMMENT ON TABLE user_roles_spektra IS 'Pivot table: User ↔ Role (many-to-many)';

-- ============================================
-- DOWN Migration
-- ============================================

DROP TABLE IF EXISTS user_roles_spektra CASCADE;
