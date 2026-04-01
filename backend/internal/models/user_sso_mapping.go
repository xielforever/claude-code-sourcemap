package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type UserSSOMapping struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	SSOConfigID  uint           `gorm:"not null;index" json:"sso_config_id"`
	ProviderType string         `gorm:"not null;size:20" json:"provider_type"`
	SSOUID       string         `gorm:"not null;size:255;index" json:"sso_uid"`
	ProfileData  datatypes.JSON `gorm:"type:text" json:"profile_data"`
	LastUsedAt   *time.Time    `json:"last_used_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	SSOConfig SSOConfig `gorm:"foreignKey:SSOConfigID" json:"sso_config,omitempty"`
}
