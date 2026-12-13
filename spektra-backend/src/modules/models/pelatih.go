package models

import (
	"time"

	"gorm.io/gorm"
)

type Pelatih struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Nama           string         `gorm:"size:255;not null" json:"nama"`
	Username       string         `gorm:"size:100;uniqueIndex;not null" json:"username"`
	Password       string         `gorm:"size:255;not null" json:"-"`
	NIK            *string        `gorm:"size:16;uniqueIndex" json:"nik"`
	Telepon        *string        `gorm:"size:20" json:"telepon"`
	Email          *string        `gorm:"size:255;uniqueIndex" json:"email"`
	NPWP           *string        `gorm:"size:30;uniqueIndex" json:"npwp"`
	NomorRekening  *string        `gorm:"size:50" json:"nomor_rekening"`
	KTPUrl         *string        `gorm:"type:text" json:"ktp_url"`
	FotoProfilUrl  *string        `gorm:"type:text" json:"foto_profil_url"`
	NPWPUrl        *string        `gorm:"type:text" json:"npwp_url"`
	RekeningUrl    *string        `gorm:"type:text" json:"rekening_url"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	Roles          []Role         `gorm:"many2many:pelatih_roles_spektra;foreignKey:ID;joinForeignKey:PelatihID;References:ID;joinReferences:RoleID" json:"roles,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (Pelatih) TableName() string {
	return "pelatih_spektra"
}

// Get all permissions from roles
func (p *Pelatih) GetPermissions(db *gorm.DB) ([]Permission, error) {
	var permissions []Permission
	err := db.Raw(`
		SELECT DISTINCT p.* 
		FROM permissions_spektra p
		JOIN role_permissions_spektra rp ON rp.permission_id = p.id
		JOIN pelatih_roles_spektra pr ON pr.role_id = rp.role_id
		WHERE pr.pelatih_id = ?
	`, p.ID).Scan(&permissions).Error
	
	return permissions, err
}

// Check if pelatih has specific permission
func (p *Pelatih) HasPermission(db *gorm.DB, permissionName string) bool {
	var count int64
	db.Raw(`
		SELECT COUNT(*) 
		FROM permissions_spektra p
		JOIN role_permissions_spektra rp ON rp.permission_id = p.id
		JOIN pelatih_roles_spektra pr ON pr.role_id = rp.role_id
		WHERE pr.pelatih_id = ? AND p.name = ?
	`, p.ID, permissionName).Scan(&count)
	
	return count > 0
}

// Assign role to pelatih
func (p *Pelatih) AssignRole(db *gorm.DB, roleID uint) error {
	return db.Exec(`
		INSERT INTO pelatih_roles_spektra (pelatih_id, role_id) 
		VALUES (?, ?) 
		ON CONFLICT (pelatih_id, role_id) DO NOTHING
	`, p.ID, roleID).Error
}

// Remove role from pelatih
func (p *Pelatih) RemoveRole(db *gorm.DB, roleID uint) error {
	return db.Exec(`
		DELETE FROM pelatih_roles_spektra 
		WHERE pelatih_id = ? AND role_id = ?
	`, p.ID, roleID).Error
}
