package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"HPCP-P/IAM-Authentication-service/internal/models"
	"HPCP-P/IAM-Authentication-service/internal/repository"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrUserExists      = errors.New("user already exists")
	ErrInvalidPassword = errors.New("invalid password")
	ErrEmailExists     = errors.New("email already exists")
)

// UserService 用户服务（基于PostgreSQL + Redis）
type UserService struct {
	repo repository.UserRepository
}

// NewUserService 创建用户服务
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(req *models.RegisterRequest) (*models.User, error) {
	ctx := context.Background()

	// 检查用户名是否存在
	if existingUser, _ := s.repo.GetByUsername(ctx, req.Username); existingUser != nil {
		return nil, ErrUserExists
	}

	// 检查邮箱是否存在
	if existingUser, _ := s.repo.GetByEmail(ctx, req.Email); existingUser != nil {
		return nil, ErrEmailExists
	}

	// 生成密码哈希
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &models.User{
		ID:           uuid.New().String(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(passwordHash),
		Roles:        []string{"user"}, // 默认角色
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 保存到数据库
	if err := s.repo.Create(ctx, user, user.Roles); err != nil {
		return nil, err
	}

	return user, nil
}

// Authenticate 认证用户
func (s *UserService) Authenticate(username, password string) (*models.User, error) {
	ctx := context.Background()

	// 从数据库查找用户
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidPassword
	}

	return user, nil
}

// GetUserByID 根据ID获取用户（优先从Redis缓存）
func (s *UserService) GetUserByID(userID string) (*models.User, error) {
	ctx := context.Background()
	return s.repo.GetByID(ctx, userID)
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	ctx := context.Background()
	return s.repo.GetByUsername(ctx, username)
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(user *models.User) error {
	ctx := context.Background()
	user.UpdatedAt = time.Now()
	return s.repo.Update(ctx, user)
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(userID string) error {
	ctx := context.Background()
	return s.repo.Delete(ctx, userID)
}

// AddRole 为用户添加角色
func (s *UserService) AddRole(userID, role string) error {
	ctx := context.Background()
	return s.repo.AddRole(ctx, userID, role)
}

// RemoveRole 移除用户角色
func (s *UserService) RemoveRole(userID, role string) error {
	ctx := context.Background()
	return s.repo.RemoveRole(ctx, userID, role)
}
