package database

import (
	"fmt"

	"github.com/oneit/backend/internal/models"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
)

func Verify() error {
	logger.Log.Info("Verifying database data...")

	// 验证角色
	var roleCount int64
	if err := DB.Model(&models.Role{}).Count(&roleCount).Error; err != nil {
		return fmt.Errorf("failed to count roles: %w", err)
	}
	logger.Log.Info("Roles count", zap.Int64("count", roleCount))

	// 验证权限
	var permCount int64
	if err := DB.Model(&models.Permission{}).Count(&permCount).Error; err != nil {
		return fmt.Errorf("failed to count permissions: %w", err)
	}
	logger.Log.Info("Permissions count", zap.Int64("count", permCount))

	// 验证角色权限关联
	var rpCount int64
	if err := DB.Model(&models.RolePermission{}).Count(&rpCount).Error; err != nil {
		return fmt.Errorf("failed to count role_permissions: %w", err)
	}
	logger.Log.Info("RolePermissions count", zap.Int64("count", rpCount))

	// 列出所有角色和权限
	var roles []models.Role
	if err := DB.Preload("RolePermissions.Permission").Find(&roles).Error; err != nil {
		return fmt.Errorf("failed to load roles: %w", err)
	}

	for _, role := range roles {
		permNames := make([]string, 0, len(role.RolePermissions))
		for _, rp := range role.RolePermissions {
			permNames = append(permNames, rp.Permission.Code)
		}
		logger.Log.Info("Role", zap.String("name", role.Name), zap.Strings("permissions", permNames))
	}

	logger.Log.Info("Database verification completed")
	return nil
}
