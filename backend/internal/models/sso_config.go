package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type SSOConfig struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ProviderName string         `gorm:"not null;size:100" json:"provider_name"`
	ProviderType string         `gorm:"not null;size:20;index" json:"provider_type"`
	Config       datatypes.JSON `gorm:"type:text" json:"config"`
	IsEnabled    bool           `gorm:"default:true" json:"is_enabled"`
	SortOrder    int            `gorm:"default:0" json:"sort_order"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	UserSSOMappings []UserSSOMapping `gorm:"foreignKey:SSOConfigID" json:"user_sso_mappings,omitempty"`
}

const (
	SSOProviderTypeOAuth2 = "oauth2"
	SSOProviderTypeSAML   = "saml"
	SSOProviderTypeLDAP   = "ldap"
)
