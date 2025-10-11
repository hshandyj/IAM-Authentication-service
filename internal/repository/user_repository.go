package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"HPCP-P/IAM-Authentication-service/internal/cache"
	"HPCP-P/IAM-Authentication-service/internal/models"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	Create(ctx context.Context, user *models.User, roles []string) error
	GetByID(ctx context.Context, userID string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, userID string) error
	GetRoles(ctx context.Context, userID string) ([]string, error)
	AddRole(ctx context.Context, userID, role string) error
	RemoveRole(ctx context.Context, userID, role string) error
}

// PostgresUserRepository PostgreSQL用户仓储实现
type PostgresUserRepository struct {
	db    *pgxpool.Pool
	cache *cache.RedisCache
}

// NewPostgresUserRepository 创建用户仓储
func NewPostgresUserRepository(db *pgxpool.Pool, cache *cache.RedisCache) UserRepository {
	return &PostgresUserRepository{
		db:    db,
		cache: cache,
	}
}

// Create 创建用户
func (r *PostgresUserRepository) Create(ctx context.Context, user *models.User, roles []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback(ctx)

	// 插入用户
	query := `
		INSERT INTO users (id, username, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = tx.Exec(ctx, query, user.ID, user.Username, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert user failed: %w", err)
	}

	// 插入用户角色
	for _, role := range roles {
		roleQuery := `INSERT INTO user_roles (user_id, role) VALUES ($1, $2)`
		if _, err := tx.Exec(ctx, roleQuery, user.ID, role); err != nil {
			return fmt.Errorf("insert user role failed: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

// GetByID 根据ID获取用户
func (r *PostgresUserRepository) GetByID(ctx context.Context, userID string) (*models.User, error) {
	// 先尝试从缓存获取
	if r.cache != nil {
		var cachedUser models.User
		if err := r.cache.GetCachedUser(ctx, userID, &cachedUser); err == nil {
			// 获取角色
			roles, _ := r.GetRoles(ctx, userID)
			cachedUser.Roles = roles
			return &cachedUser, nil
		}
	}

	// 从数据库获取
	query := `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE id = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("query user failed: %w", err)
	}

	// 获取角色
	roles, err := r.GetRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles

	// 缓存用户信息
	if r.cache != nil {
		r.cache.CacheUser(ctx, userID, &user, 10*time.Minute)
	}

	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *PostgresUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE username = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("query user failed: %w", err)
	}

	// 获取角色
	roles, err := r.GetRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles

	return &user, nil
}

// GetByEmail 根据邮箱获取用户
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE email = $1`

	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("query user failed: %w", err)
	}

	// 获取角色
	roles, err := r.GetRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles

	return &user, nil
}

// Update 更新用户
func (r *PostgresUserRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users 
		SET username = $1, email = $2, password_hash = $3, updated_at = $4
		WHERE id = $5
	`

	_, err := r.db.Exec(ctx, query, user.Username, user.Email, user.PasswordHash, time.Now(), user.ID)
	if err != nil {
		return fmt.Errorf("update user failed: %w", err)
	}

	// 使缓存失效
	if r.cache != nil {
		r.cache.InvalidateUser(ctx, user.ID)
	}

	return nil
}

// Delete 删除用户
func (r *PostgresUserRepository) Delete(ctx context.Context, userID string) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("delete user failed: %w", err)
	}

	// 使缓存失效
	if r.cache != nil {
		r.cache.InvalidateUser(ctx, userID)
		r.cache.InvalidateUserPermissions(ctx, userID)
	}

	return nil
}

// GetRoles 获取用户角色
func (r *PostgresUserRepository) GetRoles(ctx context.Context, userID string) ([]string, error) {
	query := `SELECT role FROM user_roles WHERE user_id = $1`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query roles failed: %w", err)
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

// AddRole 添加用户角色
func (r *PostgresUserRepository) AddRole(ctx context.Context, userID, role string) error {
	query := `INSERT INTO user_roles (user_id, role) VALUES ($1, $2) ON CONFLICT DO NOTHING`

	_, err := r.db.Exec(ctx, query, userID, role)
	if err != nil {
		return fmt.Errorf("add role failed: %w", err)
	}

	// 使缓存失效
	if r.cache != nil {
		r.cache.InvalidateUser(ctx, userID)
		r.cache.InvalidateUserPermissions(ctx, userID)
	}

	return nil
}

// RemoveRole 移除用户角色
func (r *PostgresUserRepository) RemoveRole(ctx context.Context, userID, role string) error {
	query := `DELETE FROM user_roles WHERE user_id = $1 AND role = $2`

	_, err := r.db.Exec(ctx, query, userID, role)
	if err != nil {
		return fmt.Errorf("remove role failed: %w", err)
	}

	// 使缓存失效
	if r.cache != nil {
		r.cache.InvalidateUser(ctx, userID)
		r.cache.InvalidateUserPermissions(ctx, userID)
	}

	return nil
}
