package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"HPCP-P/IAM-Authentication-service/internal/cache"
	"HPCP-P/IAM-Authentication-service/internal/models"
)

// PermissionRepository 权限仓储接口
type PermissionRepository interface {
	CheckPermission(ctx context.Context, roles []string, resource, action string) (bool, error)
	GetRolePermissions(ctx context.Context, role string) ([]models.Permission, error)
	AddPermission(ctx context.Context, role, resource, action string) error
	RemovePermission(ctx context.Context, role, resource, action string) error
}

// PostgresPermissionRepository PostgreSQL权限仓储实现
type PostgresPermissionRepository struct {
	db    *pgxpool.Pool
	cache *cache.RedisCache
}

// NewPostgresPermissionRepository 创建权限仓储
func NewPostgresPermissionRepository(db *pgxpool.Pool, cache *cache.RedisCache) PermissionRepository {
	return &PostgresPermissionRepository{
		db:    db,
		cache: cache,
	}
}

// CheckPermission 检查权限
func (r *PostgresPermissionRepository) CheckPermission(ctx context.Context, roles []string, resource, action string) (bool, error) {
	// 尝试从缓存获取
	if r.cache != nil && len(roles) > 0 {
		// 简化：只缓存第一个角色的权限
		cached, err := r.cache.GetCachedPermission(ctx, roles[0], resource, action)
		if err == nil {
			return cached, nil
		}
	}

	// 从数据库查询
	query := `
		SELECT EXISTS(
			SELECT 1 FROM permissions 
			WHERE role = ANY($1) AND resource = $2 AND action = $3
		)
	`

	var allowed bool
	err := r.db.QueryRow(ctx, query, roles, resource, action).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check permission failed: %w", err)
	}

	// 缓存结果
	if r.cache != nil && len(roles) > 0 {
		r.cache.CachePermission(ctx, roles[0], resource, action, allowed, 30*time.Minute)
	}

	return allowed, nil
}

// GetRolePermissions 获取角色的所有权限
func (r *PostgresPermissionRepository) GetRolePermissions(ctx context.Context, role string) ([]models.Permission, error) {
	query := `SELECT resource, action FROM permissions WHERE role = $1`

	rows, err := r.db.Query(ctx, query, role)
	if err != nil {
		return nil, fmt.Errorf("query permissions failed: %w", err)
	}
	defer rows.Close()

	var permissions []models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(&perm.Resource, &perm.Action); err != nil {
			return nil, err
		}
		permissions = append(permissions, perm)
	}

	return permissions, nil
}

// AddPermission 添加权限
func (r *PostgresPermissionRepository) AddPermission(ctx context.Context, role, resource, action string) error {
	query := `
		INSERT INTO permissions (role, resource, action) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (role, resource, action) DO NOTHING
	`

	_, err := r.db.Exec(ctx, query, role, resource, action)
	if err != nil {
		return fmt.Errorf("add permission failed: %w", err)
	}

	return nil
}

// RemovePermission 移除权限
func (r *PostgresPermissionRepository) RemovePermission(ctx context.Context, role, resource, action string) error {
	query := `DELETE FROM permissions WHERE role = $1 AND resource = $2 AND action = $3`

	_, err := r.db.Exec(ctx, query, role, resource, action)
	if err != nil {
		return fmt.Errorf("remove permission failed: %w", err)
	}

	return nil
}
