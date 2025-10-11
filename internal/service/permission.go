package service

import (
	"context"

	"HPCP-P/IAM-Authentication-service/internal/models"
	"HPCP-P/IAM-Authentication-service/internal/repository"
)

// PermissionService 权限服务（基于PostgreSQL + Redis）
type PermissionService struct {
	repo repository.PermissionRepository
}

// NewPermissionService 创建权限服务
func NewPermissionService(repo repository.PermissionRepository) *PermissionService {
	return &PermissionService{
		repo: repo,
	}
}

// CheckPermission 检查用户是否有特定权限（优先从Redis缓存）
func (s *PermissionService) CheckPermission(userRoles []string, resource, action string) bool {
	ctx := context.Background()

	allowed, err := s.repo.CheckPermission(ctx, userRoles, resource, action)
	if err != nil {
		return false
	}

	return allowed
}

// GetRolePermissions 获取角色的所有权限
func (s *PermissionService) GetRolePermissions(roleName string) ([]models.Permission, bool) {
	ctx := context.Background()

	permissions, err := s.repo.GetRolePermissions(ctx, roleName)
	if err != nil {
		return nil, false
	}

	return permissions, true
}

// AddPermission 添加权限
func (s *PermissionService) AddPermission(role, resource, action string) error {
	ctx := context.Background()
	return s.repo.AddPermission(ctx, role, resource, action)
}

// RemovePermission 移除权限
func (s *PermissionService) RemovePermission(role, resource, action string) error {
	ctx := context.Background()
	return s.repo.RemovePermission(ctx, role, resource, action)
}
