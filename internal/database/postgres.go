package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

// PostgresDB PostgreSQL数据库连接
type PostgresDB struct {
	pool   *pgxpool.Pool
	logger *logrus.Logger
}

// NewPostgresDB 创建PostgreSQL连接
func NewPostgresDB(dsn string) (*PostgresDB, error) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 配置连接池
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn failed: %w", err)
	}

	// 设置连接池参数
	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	// 创建连接池
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create connection pool failed: %w", err)
	}

	// 测试连接
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database failed: %w", err)
	}

	logger.Info("PostgreSQL connected successfully")

	return &PostgresDB{
		pool:   pool,
		logger: logger,
	}, nil
}

// Close 关闭数据库连接
func (db *PostgresDB) Close() {
	db.pool.Close()
	db.logger.Info("PostgreSQL connection closed")
}

// GetPool 获取连接池
func (db *PostgresDB) GetPool() *pgxpool.Pool {
	return db.pool
}

// InitSchema 初始化数据库表结构
func (db *PostgresDB) InitSchema(ctx context.Context) error {
	schema := `
	-- 用户表
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(36) PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	-- 用户角色表
	CREATE TABLE IF NOT EXISTS user_roles (
		user_id VARCHAR(36) NOT NULL,
		role VARCHAR(50) NOT NULL,
		PRIMARY KEY (user_id, role),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	-- 角色表
	CREATE TABLE IF NOT EXISTS roles (
		name VARCHAR(50) PRIMARY KEY,
		description TEXT
	);

	-- 权限表
	CREATE TABLE IF NOT EXISTS permissions (
		id SERIAL PRIMARY KEY,
		role VARCHAR(50) NOT NULL,
		resource VARCHAR(100) NOT NULL,
		action VARCHAR(50) NOT NULL,
		UNIQUE (role, resource, action),
		FOREIGN KEY (role) REFERENCES roles(name) ON DELETE CASCADE
	);

	-- 刷新令牌表（用于存储刷新令牌，支持撤销）
	CREATE TABLE IF NOT EXISTS refresh_tokens (
		id SERIAL PRIMARY KEY,
		user_id VARCHAR(36) NOT NULL,
		token_hash VARCHAR(255) UNIQUE NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		revoked BOOLEAN DEFAULT FALSE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	-- 创建索引
	CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
	`

	if _, err := db.pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("init schema failed: %w", err)
	}

	db.logger.Info("Database schema initialized successfully")
	return nil
}

// SeedDefaultData 初始化默认数据
func (db *PostgresDB) SeedDefaultData(ctx context.Context) error {
	// 插入默认角色
	roles := `
	INSERT INTO roles (name, description) VALUES
		('admin', 'Administrator with full access'),
		('user', 'Regular user with basic access'),
		('guest', 'Guest user with read-only access')
	ON CONFLICT (name) DO NOTHING;
	`

	if _, err := db.pool.Exec(ctx, roles); err != nil {
		return fmt.Errorf("seed roles failed: %w", err)
	}

	// 插入默认权限
	permissions := `
	INSERT INTO permissions (role, resource, action) VALUES
		-- admin权限
		('admin', 'documents', 'read'),
		('admin', 'documents', 'write'),
		('admin', 'documents', 'delete'),
		('admin', 'users', 'read'),
		('admin', 'users', 'write'),
		('admin', 'users', 'delete'),
		('admin', 'analytics', 'read'),
		('admin', 'system', 'admin'),
		-- user权限
		('user', 'documents', 'read'),
		('user', 'documents', 'write'),
		('user', 'users', 'read'),
		-- guest权限
		('guest', 'documents', 'read')
	ON CONFLICT (role, resource, action) DO NOTHING;
	`

	if _, err := db.pool.Exec(ctx, permissions); err != nil {
		return fmt.Errorf("seed permissions failed: %w", err)
	}

	db.logger.Info("Default data seeded successfully")
	return nil
}

