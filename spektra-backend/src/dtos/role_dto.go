package dtos

type CreateRoleRequest struct {
	Name          string `json:"name" validate:"required,min=3,max=50"`
	DisplayName   string `json:"display_name" validate:"required,min=3,max=100"`
	Description   string `json:"description" validate:"omitempty,max=500"`
	PermissionIDs []uint `json:"permission_ids" validate:"omitempty"`
}

type UpdateRoleRequest struct {
	Name          *string `json:"name" validate:"omitempty,min=3,max=50"`
	DisplayName   *string `json:"display_name" validate:"omitempty,min=3,max=100"`
	Description   *string `json:"description" validate:"omitempty,max=500"`
	PermissionIDs *[]uint `json:"permission_ids" validate:"omitempty"`
}

type RoleDetailResponse struct {
	ID          uint                 `json:"id"`
	Name        string               `json:"name"`
	DisplayName string               `json:"display_name"`
	Description string               `json:"description"`
	Permissions []PermissionResponse `json:"permissions"`
	CreatedAt   string               `json:"created_at"`
	UpdatedAt   string               `json:"updated_at"`
}
