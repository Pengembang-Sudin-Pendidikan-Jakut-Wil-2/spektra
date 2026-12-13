package dtos

type CreatePelatihRequest struct {
	Nama          string  `json:"nama" validate:"required,min=3,max=255"`
	Username      string  `json:"username" validate:"required,min=3,max=100"`
	Password      string  `json:"password" validate:"required,min=8"`
	RoleID        uint    `json:"role_id" validate:"required"`
	NIK           *string `json:"nik" validate:"omitempty,len=16,numeric"`
	Telepon       *string `json:"telepon" validate:"omitempty,min=10,max=20"`
	Email         *string `json:"email" validate:"omitempty,email"`
	NPWP          *string `json:"npwp" validate:"omitempty,min=15,max=30"`
	NomorRekening *string `json:"nomor_rekening" validate:"omitempty,max=50"`
}

type UpdatePelatihRequest struct {
	Nama          *string `json:"nama" validate:"omitempty,min=3,max=255"`
	Username      *string `json:"username" validate:"omitempty,min=3,max=100"`
	Password      *string `json:"password" validate:"omitempty,min=8"`
	RoleID        *uint   `json:"role_id" validate:"omitempty"`
	NIK           *string `json:"nik" validate:"omitempty,len=16,numeric"`
	Telepon       *string `json:"telepon" validate:"omitempty,min=10,max=20"`
	Email         *string `json:"email" validate:"omitempty,email"`
	NPWP          *string `json:"npwp" validate:"omitempty,min=15,max=30"`
	NomorRekening *string `json:"nomor_rekening" validate:"omitempty,max=50"`
	IsActive      *bool   `json:"is_active"`
}

type PelatihResponse struct {
	ID             uint                  `json:"id"`
	Nama           string                `json:"nama"`
	Username       string                `json:"username"`
	NIK            *string               `json:"nik"`
	Telepon        *string               `json:"telepon"`
	Email          *string               `json:"email"`
	NPWP           *string               `json:"npwp"`
	NomorRekening  *string               `json:"nomor_rekening"`
	KTPUrl         *string               `json:"ktp_url"`
	FotoProfilUrl  *string               `json:"foto_profil_url"`
	NPWPUrl        *string               `json:"npwp_url"`
	RekeningUrl    *string               `json:"rekening_url"`
	IsActive       bool                  `json:"is_active"`
	Roles          []RoleResponse        `json:"roles"`
	Permissions    []PermissionResponse  `json:"permissions"`
	CreatedAt      string                `json:"created_at"`
	UpdatedAt      string                `json:"updated_at"`
}

type UploadFileRequest struct {
	FileType string `form:"file_type" validate:"required,oneof=ktp foto_profil npwp rekening"`
}
