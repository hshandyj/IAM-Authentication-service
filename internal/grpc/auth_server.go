package grpc

import (
	"context"

	"github.com/sirupsen/logrus"

	"HPCP-P/IAM-Authentication-service/internal/service"
	pb "HPCP-P/IAM-Authentication-service/proto/auth"
)

// AuthServer gRPC认证服务器
type AuthServer struct {
	pb.UnimplementedAuthServiceServer
	jwtService        *service.JWTService
	userService       *service.UserService
	permissionService *service.PermissionService
	logger            *logrus.Logger
}

// NewAuthServer 创建认证服务器
func NewAuthServer(
	jwtService *service.JWTService,
	userService *service.UserService,
	permissionService *service.PermissionService,
) *AuthServer {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	return &AuthServer{
		jwtService:        jwtService,
		userService:       userService,
		permissionService: permissionService,
		logger:            logger,
	}
}

// ValidateToken 验证token
func (s *AuthServer) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	s.logger.WithField("token_prefix", req.Token[:min(len(req.Token), 20)]+"...").Info("Validating token")

	// 验证JWT token
	claims, err := s.jwtService.ValidateToken(req.Token)
	if err != nil {
		s.logger.WithError(err).Warn("Token validation failed")
		return &pb.ValidateTokenResponse{
			Valid:        false,
			ErrorMessage: err.Error(),
		}, nil
	}

	// 验证用户是否存在
	user, err := s.userService.GetUserByID(claims.UserID)
	if err != nil {
		s.logger.WithError(err).Warn("User not found")
		return &pb.ValidateTokenResponse{
			Valid:        false,
			ErrorMessage: "user not found",
		}, nil
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
	}).Info("Token validated successfully")

	return &pb.ValidateTokenResponse{
		Valid:    true,
		UserId:   user.ID,
		Username: user.Username,
	}, nil
}

// GetUserInfo 获取用户信息
func (s *AuthServer) GetUserInfo(ctx context.Context, req *pb.GetUserInfoRequest) (*pb.GetUserInfoResponse, error) {
	s.logger.WithField("user_id", req.UserId).Info("Getting user info")

	// 获取用户信息
	user, err := s.userService.GetUserByID(req.UserId)
	if err != nil {
		s.logger.WithError(err).Warn("User not found")
		return &pb.GetUserInfoResponse{
			ErrorMessage: err.Error(),
		}, nil
	}

	return &pb.GetUserInfoResponse{
		UserId:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		Roles:    user.Roles,
	}, nil
}

// CheckPermission 检查权限
func (s *AuthServer) CheckPermission(ctx context.Context, req *pb.CheckPermissionRequest) (*pb.CheckPermissionResponse, error) {
	s.logger.WithFields(logrus.Fields{
		"user_id":  req.UserId,
		"resource": req.Resource,
		"action":   req.Action,
	}).Info("Checking permission")

	// 获取用户信息
	user, err := s.userService.GetUserByID(req.UserId)
	if err != nil {
		s.logger.WithError(err).Warn("User not found")
		return &pb.CheckPermissionResponse{
			Allowed:      false,
			ErrorMessage: "user not found",
		}, nil
	}

	// 检查权限
	allowed := s.permissionService.CheckPermission(user.Roles, req.Resource, req.Action)

	if allowed {
		s.logger.Info("Permission check passed")
	} else {
		s.logger.Warn("Permission check failed - insufficient permissions")
	}

	return &pb.CheckPermissionResponse{
		Allowed: allowed,
	}, nil
}

// min 辅助函数
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
