package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"ServerConfig"`
	GRPC     GRPCConfig     `yaml:"GRPCConfig"`
	JWT      JWTConfig      `yaml:"JWTConfig"`
	Database DatabaseConfig `yaml:"DatabaseConfig"`
	Redis    RedisConfig    `yaml:"RedisConfig"`
}

type ServerConfig struct {
	HTTPPort string `yaml:"HTTPPort"`
	GRPCPort string `yaml:"GRPCPort"`
}

type GRPCConfig struct {
	Host string `yaml:"Host"`
	Port string `yaml:"Port"`
}

type JWTConfig struct {
	SecretKey            string `yaml:"SecretKey"`
	AccessTokenDuration  int    `yaml:"AccessTokenDuration"`  // 分钟
	RefreshTokenDuration int    `yaml:"RefreshTokenDuration"` // 小时
}

type DatabaseConfig struct {
	Host     string `yaml:"Host"`
	Port     string `yaml:"Port"`
	User     string `yaml:"User"`
	Password string `yaml:"Password"`
	DBName   string `yaml:"DBName"`
	SSLMode  string `yaml:"SSLMode"`
}

// GetDSN 获取数据库连接字符串
func (d *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}

type RedisConfig struct {
	Url     string `yaml:"Url"`
	Token   string `yaml:"Token"`
	DB      int    `yaml:"DB"`
	Enabled bool   `yaml:"Enabled"` // 是否启用Redis缓存
}

func Load() *Config {

	loadEnvFile()
	// 默认配置
	defaultConfig := &Config{
		Server: ServerConfig{
			HTTPPort: "8090",
			GRPCPort: "50051",
		},
		GRPC: GRPCConfig{
			Host: "0.0.0.0",
			Port: "50051",
		},
		JWT: JWTConfig{
			SecretKey:            "your-secret-key-change-this-in-production",
			AccessTokenDuration:  60,  // 60分钟
			RefreshTokenDuration: 168, // 7天
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "iam_user",
			Password: "iam_password",
			DBName:   "iam_db",
			SSLMode:  "disable",
		},
		Redis: RedisConfig{
			Url:     "localhost:6379",
			Token:   "",
			DB:      0,
			Enabled: true,
		},
	}

	// 尝试加载YAML配置
	yamlPath := findYAMLConfig()
	if yamlPath == "" {
		fmt.Println("Warning: No YAML config found, using defaults")
		return defaultConfig
	}

	// 读取并解析YAML文件
	data, err := os.ReadFile(yamlPath)
	if err != nil {
		fmt.Printf("Warning: Failed to read YAML config: %v\n", err)
		return defaultConfig
	}

	// 解析YAML到配置结构
	if err := yaml.Unmarshal(data, defaultConfig); err != nil {
		fmt.Printf("Warning: Failed to parse YAML config: %v\n", err)
		return defaultConfig
	}

	// 从环境变量覆盖敏感配置
	if jwtSecret := os.Getenv("JWT_SECRET_KEY"); jwtSecret != "" {
		defaultConfig.JWT.SecretKey = jwtSecret
	}

	if dbPassword := os.Getenv("PGSQL_PASSWORD"); dbPassword != "" {
		defaultConfig.Database.Password = dbPassword
	}

	if redisToken := os.Getenv("REDIS_TOKEN"); redisToken != "" {
		defaultConfig.Redis.Token = redisToken
	}

	if dbHost := os.Getenv("PGSQL_HOST"); dbHost != "" {
		defaultConfig.Database.Host = dbHost
	}

	if redisUrl := os.Getenv("REDIS_URL"); redisUrl != "" {
		defaultConfig.Redis.Url = redisUrl
	}

	return defaultConfig
}

// 查找YAML配置文件
func findYAMLConfig() string {
	// 获取当前工作目录
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	// 根据环境变量选择配置文件
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "production"
	}

	var configFile string
	switch env {
	case "debug", "development", "dev":
		configFile = "IAMConfigDebug.yaml"
	case "production", "prod", "release":
		configFile = "IAMConfig.yaml"
	default:
		configFile = "IAMConfig.yaml"
	}

	// 尝试查找配置文件
	path := filepath.Join(dir, "internal", "config", configFile)
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("Loading config from: %s (env=%s)\n", configFile, env)
		return path
	}

	return ""
}

// 加载.env文件
func loadEnvFile() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}

	// 尝试加载.env文件
	envPath := filepath.Join(dir, ".env")
	if _, err := os.Stat(envPath); err == nil {
		if err := godotenv.Load(envPath); err != nil {
			fmt.Printf("Warning: Failed to load .env file: %v\n", err)
		}
	}
}
