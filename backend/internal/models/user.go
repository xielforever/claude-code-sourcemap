package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Username      string         `gorm:"uniqueIndex;not null;size:50" json:"username"`
	Email         string         `gorm:"uniqueIndex;not null;size:100" json:"email"`
	Name          string         `gorm:"size:100" json:"name"`
	RoleID        uint           `gorm:"not null;index" json:"role_id"`
	Department    string         `gorm:"size:100" json:"department"`
	Phone         string         `gorm:"size:20" json:"phone"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`
	LastLoginAt   *time.Time    `json:"last_login_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Role                Role                `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Announcements       []Announcement      `gorm:"foreignKey:AuthorID" json:"announcements,omitempty"`
	AnnouncementReads   []AnnouncementRead  `gorm:"foreignKey:UserID" json:"announcement_reads,omitempty"`
	ServiceRequests     []ServiceRequest    `gorm:"foreignKey:RequesterID" json:"service_requests,omitempty"`
	ApprovedRequests    []ServiceRequest    `gorm:"foreignKey:ApproverID" json:"approved_requests,omitempty"`
	RequestComments     []RequestComment    `gorm:"foreignKey:UserID" json:"request_comments,omitempty"`
	UserSSOMappings     []UserSSOMapping    `gorm:"foreignKey:UserID" json:"user_sso_mappings,omitempty"`
}
