# IAM Authentication Service

## 概述

IAM (Identity and Access Management) 认证服务是HPCP高性能协作平台的核心服务之一，负责用户身份认证、授权和权限管理。

## 功能特性

- ✅ **用户认证** - JWT Token生成和验证
- ✅ **用户管理** - 用户注册、登录、信息管理
- ✅ **权限控制** - 基于角色的访问控制(RBAC)
- ✅ **gRPC服务** - 提供高性能的gRPC接口供API Gateway调用
- ✅ **HTTP API** - 提供RESTful API用于用户注册和登录
- ✅ **多角色支持** - 支持admin、user、guest等多种角色

## 架构设计

```
IAM Authentication Service
├── HTTP Server (Port 8090)      - 用户注册/登录API
├── gRPC Server (Port 50051)     - 内部服务调用接口
│
├── JWT Service                   - Token生成和验证
├── User Service                  - 用户管理
└── Permission Service            - RBAC权限管理
```

## 技术栈

- **Go 1.23+**
- **Gin** - HTTP框架
- **gRPC** - RPC框架
- **JWT** - Token认证
- **bcrypt** - 密码加密
- **Logrus** - 日志管理

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 生成Proto文件

```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/auth.proto
```

### 3. 构建项目

```bash
# 构建到bin目录
go build -o bin/IAM-Authentication-service main.go
```

### 4. 运行服务

```bash
# 开发模式
$env:GO_ENV="development"
$env:GIN_MODE="debug"
go run main.go

```

服务将启动在：
- HTTP Server: `http://localhost:8090`
- gRPC Server: `localhost:50051`

## API文档

### HTTP API

#### 1. 用户注册

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123"
}
```

#### 2. 用户登录

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "testuser",
  "password": "password123"
}
```

**响应：**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 3600
}
```

#### 3. 刷新Token

```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

#### 4. 健康检查

```bash
# 健康检查
curl http://localhost:8090/health

# 就绪检查
curl http://localhost:8090/ready
```

### gRPC API

#### 1. ValidateToken - 验证用户token

```protobuf
rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
```

#### 2. GetUserInfo - 获取用户信息

```protobuf
rpc GetUserInfo(GetUserInfoRequest) returns (GetUserInfoResponse);
```

#### 3. CheckPermission - 检查用户权限

```protobuf
rpc CheckPermission(CheckPermissionRequest) returns (CheckPermissionResponse);
```

## 默认测试账号

服务启动后会自动创建以下测试账号：

| 用户名 | 密码 | 角色 | 说明 |
|--------|------|------|------|
| admin | admin123 | admin, user | 管理员账号，拥有所有权限 |
| testuser | user123 | user | 普通用户，拥有基本权限 |

## 角色和权限

### 角色定义

- **admin** - 管理员，拥有所有权限
- **user** - 普通用户，可以读写文档
- **guest** - 访客，只能读取文档

### 权限列表

| 资源 | 操作 | admin | user | guest |
|------|------|-------|------|-------|
| documents | read | ✅ | ✅ | ✅ |
| documents | write | ✅ | ✅ | ❌ |
| documents | delete | ✅ | ❌ | ❌ |
| users | read | ✅ | ✅ | ❌ |
| users | write | ✅ | ❌ | ❌ |
| users | delete | ✅ | ❌ | ❌ |
| analytics | read | ✅ | ❌ | ❌ |
| system | admin | ✅ | ❌ | ❌ |

## 配置说明

配置文件位于 `internal/config/`：

- `IAMConfig.yaml` - 生产环境配置
- `IAMConfigDebug.yaml` - 开发环境配置


### 环境变量

- `GO_ENV` - 运行环境 (development/production)
- `JWT_SECRET_KEY` - JWT密钥（覆盖配置文件）
- `PGSQL_PASSWORD` - 数据库密码（覆盖配置文件）
- `REDIS_PASSWORD` - redis密码（覆盖配置文件）
- `GIN_MODE` - Gin模式 (debug/release)

## Docker部署

### 构建镜像

```bash
docker build -t iam-auth-service:latest .
```


## 测试示例

### 测试注册和登录

```bash
# 注册新用户
curl -X POST http://localhost:8090/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "newuser",
    "email": "newuser@example.com",
    "password": "password123"
  }'

# 登录
curl -X POST http://localhost:8090/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

### 使用Token访问API Gateway

```bash
# 将登录返回的token保存
TOKEN="your-access-token"

# 通过API Gateway访问需要认证的接口
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer $TOKEN"
```

## 项目结构

```
IAM-Authentication-service/
├── bin/                       # 编译输出目录
├── proto/                     # Protobuf定义
│   └── auth/
│       ├── auth.proto
│       ├── auth.pb.go
│       └── auth_grpc.pb.go
├── internal/
│   ├── config/               # 配置管理
│   │   ├── config.go
│   │   ├── IAMConfig.yaml
│   │   └── IAMConfigDebug.yaml
│   ├── models/               # 数据模型
│   │   └── user.go
│   ├── service/              # 业务逻辑
│   │   ├── jwt.go           # JWT服务
│   │   ├── user.go          # 用户服务
│   │   └── permission.go    # 权限服务
│   ├── grpc/                 # gRPC服务实现
│   │   └── auth_server.go
│   └── handlers/             # HTTP处理器
│       ├── auth.go
│       └── health.go
├── deploy/                   # 部署配置
│   └── iam_auth_k8s.yaml
├── main.go                   # 程序入口
├── Dockerfile                # Docker配置
├── go.mod                    # Go模块定义
└── README.md                 # 本文件
```

## 与API Gateway集成

API Gateway通过gRPC调用本服务进行认证：

```go
// API Gateway配置
GRPC:
  AuthServiceAddr: "localhost:50051"  // IAM服务地址
```

认证流程：
1. 用户通过IAM服务登录获取JWT Token
2. 用户携带Token访问API Gateway
3. API Gateway调用IAM服务的ValidateToken验证Token
4. API Gateway调用CheckPermission检查用户权限
5. 验证通过后转发请求到后端服务

## 安全建议

1. ⚠️ **生产环境必须修改JWT密钥** - 使用环境变量设置强随机密钥
2. ⚠️ **使用HTTPS** - 生产环境应启用TLS加密
3. ⚠️ **限制gRPC访问** - gRPC端口应只对内部服务开放
4. ⚠️ **定期更换密钥** - 建议定期轮换JWT密钥
5. ⚠️ **使用数据库** - 生产环境应使用持久化存储（PostgreSQL/MySQL）替代内存存储

## 开发计划

- [ ] 添加数据库持久化支持（PostgreSQL）
- [ ] 实现用户信息更新API
- [ ] 添加密码重置功能
- [ ] 实现OAuth2/OIDC支持
- [ ] 添加审计日志
- [ ] 实现多因素认证（MFA）
- [ ] 添加单元测试和集成测试

## License

MIT License
