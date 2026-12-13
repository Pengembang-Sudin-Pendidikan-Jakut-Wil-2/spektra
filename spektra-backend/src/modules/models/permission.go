package models

import (
	"time"
)

type Permission struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	Name        string    `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"`
	DisplayName string    `gorm:"type:varchar(100);not null" json:"display_name"`
	Description string    `gorm:"type:text" json:"description"`
	GroupName   string    `gorm:"type:varchar(50)" json:"group_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// Relations
	Roles []Role `gorm:"many2many:role_permissions_spektra;" json:"roles,omitempty"`
}

func (Permission) TableName() string {
	return "permissions_spektra"
}
