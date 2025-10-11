package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"

	"HPCP-P/IAM-Authentication-service/internal/cache"
	"HPCP-P/IAM-Authentication-service/internal/config"
	"HPCP-P/IAM-Authentication-service/internal/database"
	grpcServer "HPCP-P/IAM-Authentication-service/internal/grpc"
	"HPCP-P/IAM-Authentication-service/internal/handlers"
	"HPCP-P/IAM-Authentication-service/internal/models"
	"HPCP-P/IAM-Authentication-service/internal/repository"
	"HPCP-P/IAM-Authentication-service/internal/service"
	pb "HPCP-P/IAM-Authentication-service/proto/auth"

	"github.com/google/uuid"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 设置日志
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.Info("Starting IAM Authentication Service...")

	// 初始化PostgreSQL数据库
	logger.Info("Connecting to PostgreSQL...")
	db, err := database.NewPostgresDB(cfg.Database.GetDSN())
	if err != nil {
		logger.WithError(err).Fatal("Failed to connect to PostgreSQL")
	}
	defer db.Close()

	// 初始化数据库表结构
	ctx := context.Background()
	if err := db.InitSchema(ctx); err != nil {
		logger.WithError(err).Fatal("Failed to initialize database schema")
	}

	// 初始化默认数据（角色和权限）
	if err := db.SeedDefaultData(ctx); err != nil {
		logger.WithError(err).Fatal("Failed to seed default data")
	}

	// 初始化Redis缓存（可选）
	var redisCache *cache.RedisCache
	if cfg.Redis.Enabled {
		logger.Info("Connecting to Redis...")
		redisCache, err = cache.NewRedisCache(cfg.Redis.Url, cfg.Redis.Token, cfg.Redis.DB)
		if err != nil {
			logger.WithError(err).Warn("Failed to connect to Redis, running without cache")
			redisCache = nil
		} else {
			defer redisCache.Close()
		}
	}

	// 初始化Repository层
	userRepo := repository.NewPostgresUserRepository(db.GetPool(), redisCache)
	permissionRepo := repository.NewPostgresPermissionRepository(db.GetPool(), redisCache)

	// 初始化测试用户
	if err := initTestUsers(ctx, userRepo, logger); err != nil {
		logger.WithError(err).Warn("Failed to initialize test users")
	}

	// 初始化服务层
	jwtService := service.NewJWTService(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
	)
	userService := service.NewUserService(userRepo)
	permissionService := service.NewPermissionService(permissionRepo)

	logger.Info("Services initialized successfully")

	// 启动gRPC服务器
	go startGRPCServer(cfg, jwtService, userService, permissionService, logger)

	// 启动HTTP服务器
	startHTTPServer(cfg, jwtService, userService, logger)
}

// initTestUsers 初始化测试用户
func initTestUsers(ctx context.Context, userRepo repository.UserRepository, logger *logrus.Logger) error {
	logger.Info("Initializing test users...")

	// 检查admin用户是否存在
	if _, err := userRepo.GetByUsername(ctx, "admin"); err == nil {
		logger.Info("Test users already exist, skipping initialization")
		return nil
	}

	// 创建管理员用户
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := &models.User{
		ID:           uuid.New().String(),
		Username:     "admin",
		Email:        "admin@hpcp.com",
		PasswordHash: string(adminHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := userRepo.Create(ctx, admin, []string{"admin", "user"}); err != nil {
		return fmt.Errorf("create admin user failed: %w", err)
	}
	logger.Info("Admin user created: username=admin, password=admin123")

	// 创建普通用户
	userHash, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	testUser := &models.User{
		ID:           uuid.New().String(),
		Username:     "testuser",
		Email:        "user@hpcp.com",
		PasswordHash: string(userHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := userRepo.Create(ctx, testUser, []string{"user"}); err != nil {
		return fmt.Errorf("create test user failed: %w", err)
	}
	logger.Info("Test user created: username=testuser, password=user123")

	return nil
}

// startGRPCServer 启动gRPC服务器
func startGRPCServer(
	cfg *config.Config,
	jwtService *service.JWTService,
	userService *service.UserService,
	permissionService *service.PermissionService,
	logger *logrus.Logger,
) {
	// 创建监听器
	addr := fmt.Sprintf("%s:%s", cfg.GRPC.Host, cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.WithError(err).Fatal("Failed to listen for gRPC")
	}

	// 创建gRPC服务器
	grpcSrv := grpc.NewServer()

	// 注册认证服务
	authServer := grpcServer.NewAuthServer(jwtService, userService, permissionService)
	pb.RegisterAuthServiceServer(grpcSrv, authServer)

	logger.WithField("address", addr).Info("gRPC server started")

	// 启动服务器
	if err := grpcSrv.Serve(lis); err != nil {
		logger.WithError(err).Fatal("Failed to serve gRPC")
	}
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer(
	cfg *config.Config,
	jwtService *service.JWTService,
	userService *service.UserService,
	logger *logrus.Logger,
) {
	// 设置Gin模式
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin路由器
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(jwtService, userService)
	healthHandler := handlers.NewHealthHandler()

	// 健康检查路由
	r.GET("/health", healthHandler.HealthCheck)
	r.GET("/ready", healthHandler.ReadinessCheck)

	// API路由
	api := r.Group("/api/v1")
	{
		// 认证路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}
	}

	// 根路由
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "HPCP IAM Authentication Service",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := ":" + cfg.Server.HTTPPort
		logger.WithField("port", cfg.Server.HTTPPort).Info("HTTP server started")
		if err := r.Run(addr); err != nil {
			logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	<-quit
	logger.Info("Shutting down IAM Authentication Service...")
}
