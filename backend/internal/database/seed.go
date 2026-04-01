package database

import (
	"github.com/oneit/backend/internal/models"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
)

func Seed() error {
	logger.Log.Info("Seeding initial data...")

	// 1. 创建角色
	roles := []models.Role{
		{Name: models.RoleAdmin, Description: "系统管理员，拥有所有权限"},
		{Name: models.RoleApprover, Description: "审批者，可以审批服务申请"},
		{Name: models.RoleUser, Description: "普通用户，可以查看公告和提交申请"},
	}

	for _, role := range roles {
		if err := DB.FirstOrCreate(&role, models.Role{Name: role.Name}).Error; err != nil {
			return err
		}
	}

	// 2. 创建权限
	permissions := []models.Permission{
		{Name: "创建公告", Code: models.PermissionAnnouncementCreate, Module: "announcement"},
		{Name: "查看公告", Code: models.PermissionAnnouncementRead, Module: "announcement"},
		{Name: "更新公告", Code: models.PermissionAnnouncementUpdate, Module: "announcement"},
		{Name: "删除公告", Code: models.PermissionAnnouncementDelete, Module: "announcement"},
		{Name: "提交申请", Code: models.PermissionRequestCreate, Module: "request"},
		{Name: "查看申请", Code: models.PermissionRequestRead, Module: "request"},
		{Name: "审批申请", Code: models.PermissionRequestApprove, Module: "request"},
		{Name: "管理用户", Code: models.PermissionUserManage, Module: "user"},
	}

	for _, perm := range permissions {
		if err := DB.FirstOrCreate(&perm, models.Permission{Code: perm.Code}).Error; err != nil {
			return err
		}
	}

	// 3. 为角色分配权限
	var adminRole models.Role
	if err := DB.Where("name = ?", models.RoleAdmin).First(&adminRole).Error; err != nil {
		return err
	}

	var approverRole models.Role
	if err := DB.Where("name = ?", models.RoleApprover).First(&approverRole).Error; err != nil {
		return err
	}

	var userRole models.Role
	if err := DB.Where("name = ?", models.RoleUser).First(&userRole).Error; err != nil {
		return err
	}

	// 管理员拥有所有权限
	var allPerms []models.Permission
	if err := DB.Find(&allPerms).Error; err != nil {
		return err
	}

	for _, perm := range allPerms {
		rp := models.RolePermission{RoleID: adminRole.ID, PermissionID: perm.ID}
		if err := DB.FirstOrCreate(&rp, rp).Error; err != nil {
			return err
		}
	}

	// 审批者权限
	approverPermCodes := []string{
		models.PermissionAnnouncementRead,
		models.PermissionRequestCreate,
		models.PermissionRequestRead,
		models.PermissionRequestApprove,
	}

	for _, code := range approverPermCodes {
		var perm models.Permission
		if err := DB.Where("code = ?", code).First(&perm).Error; err != nil {
			continue
		}
		rp := models.RolePermission{RoleID: approverRole.ID, PermissionID: perm.ID}
		if err := DB.FirstOrCreate(&rp, rp).Error; err != nil {
			return err
		}
	}

	// 普通用户权限
	userPermCodes := []string{
		models.PermissionAnnouncementRead,
		models.PermissionRequestCreate,
		models.PermissionRequestRead,
	}

	for _, code := range userPermCodes {
		var perm models.Permission
		if err := DB.Where("code = ?", code).First(&perm).Error; err != nil {
			continue
		}
		rp := models.RolePermission{RoleID: userRole.ID, PermissionID: perm.ID}
		if err := DB.FirstOrCreate(&rp, rp).Error; err != nil {
			return err
		}
	}

	logger.Log.Info("Data seeding completed")
	return nil
}
