package models

import (
	"time"

	"gorm.io/gorm"
)

type Permission struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;not null;size:100" json:"name"`
	Code        string         `gorm:"uniqueIndex;not null;size:100" json:"code"`
	Description string         `gorm:"size:255" json:"description"`
	Module      string         `gorm:"size:50" json:"module"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	RolePermissions []RolePermission `gorm:"foreignKey:PermissionID" json:"role_permissions,omitempty"`
}

const (
	PermissionAnnouncementCreate = "announcement:create"
	PermissionAnnouncementRead   = "announcement:read"
	PermissionAnnouncementUpdate = "announcement:update"
	PermissionAnnouncementDelete = "announcement:delete"
	PermissionRequestCreate      = "request:create"
	PermissionRequestRead        = "request:read"
	PermissionRequestApprove     = "request:approve"
	PermissionUserManage         = "user:manage"
)
