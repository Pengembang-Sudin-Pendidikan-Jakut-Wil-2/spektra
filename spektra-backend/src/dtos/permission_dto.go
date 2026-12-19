package dtos

type CreatePermissionRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=50"`
	DisplayName string `json:"display_name" validate:"required,min=3,max=100"`
	Description string `json:"description" validate:"omitempty,max=500"`
	GroupName   string `json:"group_name" validate:"omitempty,max=50"`
}

type UpdatePermissionRequest struct {
	Name        *string `json:"name" validate:"omitempty,min=3,max=50"`
	DisplayName *string `json:"display_name" validate:"omitempty,min=3,max=100"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	GroupName   *string `json:"group_name" validate:"omitempty,max=50"`
}

type PermissionDetailResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	GroupName   string `json:"group_name"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
