-- +migrate Up
CREATE TABLE IF NOT EXISTS pelatih_roles_spektra (
    id BIGSERIAL PRIMARY KEY,
    pelatih_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_pelatih_roles_pelatih 
        FOREIGN KEY (pelatih_id) 
        REFERENCES pelatih_spektra(id) 
        ON DELETE CASCADE,
    CONSTRAINT fk_pelatih_roles_role 
        FOREIGN KEY (role_id) 
        REFERENCES roles_spektra(id) 
        ON DELETE CASCADE,
    CONSTRAINT unique_pelatih_role_spektra 
        UNIQUE (pelatih_id, role_id)
);

CREATE INDEX idx_pelatih_roles_pelatih ON pelatih_roles_spektra(pelatih_id);
CREATE INDEX idx_pelatih_roles_role ON pelatih_roles_spektra(role_id);

COMMENT ON TABLE pelatih_roles_spektra IS 'Pivot table: Pelatih ↔ Role (many-to-many)';

-- +migrate Down
DROP TABLE IF EXISTS pelatih_roles_spektra;
