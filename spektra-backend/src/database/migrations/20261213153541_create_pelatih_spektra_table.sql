-- +migrate Up
CREATE TABLE IF NOT EXISTS pelatih_spektra (
    id BIGSERIAL PRIMARY KEY,
    nama VARCHAR(255) NOT NULL,
    username VARCHAR(100) NOT NULL,
    password VARCHAR(255) NOT NULL,
    nik VARCHAR(16),
    telepon VARCHAR(20),
    email VARCHAR(255),
    npwp VARCHAR(30),
    nomor_rekening VARCHAR(50),
    ktp_url TEXT,
    foto_profil_url TEXT,
    npwp_url TEXT,    
    rekening_url TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- Partial unique indexes (only for non-deleted records)
CREATE UNIQUE INDEX idx_pelatih_username_unique ON pelatih_spektra(username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX idx_pelatih_nik_unique ON pelatih_spektra(nik) WHERE deleted_at IS NULL AND nik IS NOT NULL;
CREATE UNIQUE INDEX idx_pelatih_email_unique ON pelatih_spektra(email) WHERE deleted_at IS NULL AND email IS NOT NULL;
CREATE UNIQUE INDEX idx_pelatih_npwp_unique ON pelatih_spektra(npwp) WHERE deleted_at IS NULL AND npwp IS NOT NULL;

-- Regular indexes for search
CREATE INDEX idx_pelatih_is_active ON pelatih_spektra(is_active);
CREATE INDEX idx_pelatih_deleted_at ON pelatih_spektra(deleted_at);

-- +migrate Down
DROP TABLE IF EXISTS pelatih_spektra;
