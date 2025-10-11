# 构建阶段
FROM golang:1.23-alpine AS builder

# 安装必要的构建工具
RUN apk add --no-cache git protobuf-dev

WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并构建
COPY . .
RUN mkdir -p bin && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/IAM-Authentication-service main.go

# 运行阶段
FROM alpine:latest

# 安装必要的包
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

WORKDIR /app

# 从构建阶段复制二进制文件和配置
COPY --from=builder /app/bin/IAM-Authentication-service .
COPY --from=builder /app/internal/config/*.yaml ./internal/config/

# 暴露端口
EXPOSE 8090 50051

# 健康检查
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8090/health || exit 1

# 设置环境变量
ENV GIN_MODE=release
ENV GO_ENV=production

CMD ["./IAM-Authentication-service"]