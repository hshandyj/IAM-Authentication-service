package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"HPCP-P/IAM-Authentication-service/internal/models"
	"HPCP-P/IAM-Authentication-service/internal/service"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	jwtService  *service.JWTService
	userService *service.UserService
	logger      *logrus.Logger
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(jwtService *service.JWTService, userService *service.UserService) *AuthHandler {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	return &AuthHandler{
		jwtService:  jwtService,
		userService: userService,
		logger:      logger,
	}
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid registration request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// 创建用户
	user, err := h.userService.CreateUser(&req)
	if err != nil {
		h.logger.WithError(err).Warn("Failed to create user")

		statusCode := http.StatusInternalServerError
		errorCode := "CREATE_USER_FAILED"
		errorMessage := "创建用户失败"

		switch err {
		case service.ErrUserExists:
			statusCode = http.StatusConflict
			errorCode = "USER_EXISTS"
			errorMessage = "用户名已存在"
		case service.ErrEmailExists:
			statusCode = http.StatusConflict
			errorCode = "EMAIL_EXISTS"
			errorMessage = "邮箱已被使用"
		}

		c.JSON(statusCode, gin.H{
			"error": errorMessage,
			"code":  errorCode,
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
	}).Info("User registered successfully")

	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid login request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// 认证用户
	user, err := h.userService.Authenticate(req.Username, req.Password)
	if err != nil {
		h.logger.WithError(err).Warn("Authentication failed")

		statusCode := http.StatusUnauthorized
		errorMessage := "认证失败"

		switch err {
		case service.ErrUserNotFound:
			errorMessage = "用户不存在"
		case service.ErrInvalidPassword:
			errorMessage = "密码错误"
		}

		c.JSON(statusCode, gin.H{
			"error": errorMessage,
			"code":  "AUTHENTICATION_FAILED",
		})
		return
	}

	// 生成token
	accessToken, err := h.jwtService.GenerateAccessToken(user.ID, user.Username, user.Roles)
	if err != nil {
		h.logger.WithError(err).Error("Failed to generate access token")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成令牌失败",
			"code":  "TOKEN_GENERATION_FAILED",
		})
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to generate refresh token")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成刷新令牌失败",
			"code":  "TOKEN_GENERATION_FAILED",
		})
		return
	}

	h.logger.WithFields(logrus.Fields{
		"user_id":  user.ID,
		"username": user.Username,
	}).Info("User logged in successfully")

	response := models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(h.jwtService.GetAccessTokenDuration().Seconds()),
	}

	c.JSON(http.StatusOK, response)
}

// RefreshToken 刷新令牌
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Warn("Invalid refresh token request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的请求参数",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// 验证刷新令牌
	claims, err := h.jwtService.ValidateToken(req.RefreshToken)
	if err != nil {
		h.logger.WithError(err).Warn("Invalid refresh token")
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "无效的刷新令牌",
			"code":  "INVALID_REFRESH_TOKEN",
		})
		return
	}

	// 获取用户信息
	user, err := h.userService.GetUserByID(claims.UserID)
	if err != nil {
		h.logger.WithError(err).Warn("User not found")
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户不存在",
			"code":  "USER_NOT_FOUND",
		})
		return
	}

	// 生成新的访问令牌
	accessToken, err := h.jwtService.GenerateAccessToken(user.ID, user.Username, user.Roles)
	if err != nil {
		h.logger.WithError(err).Error("Failed to generate access token")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "生成令牌失败",
			"code":  "TOKEN_GENERATION_FAILED",
		})
		return
	}

	h.logger.WithField("user_id", user.ID).Info("Token refreshed successfully")

	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   int64(h.jwtService.GetAccessTokenDuration().Seconds()),
	})
}
