#!/bin/bash

# 获取版本号，如果没有设置则使用默认值
VERSION=${VERSION:-"latest"}

echo "使用版本号: $VERSION"

echo "部署Kubernetes..."

# 使用sed替换YAML文件中的版本号
sed -i "s|heshihao0720/hpcp-p-iam-authentication-service:.*|heshihao0720/hpcp-p-iam-authentication-service:$VERSION|g" iam_auth_k8s.yaml

# 替换Kubernetes YAML中的环境变量占位符
sed -i "s|\${JWT_SECRET_KEY}|$JWT_SECRET_KEY|g" iam_auth_k8s.yaml
sed -i "s|\${PGSQL_PASSWORD}|$PGSQL_PASSWORD|g" iam_auth_k8s.yaml
sed -i "s|\${REDIS_TOKEN}|$REDIS_TOKEN|g" iam_auth_k8s.yaml
sed -i "s|\${PGSQL_HOST}|$PGSQL_HOST|g" iam_auth_k8s.yaml
sed -i "s|\${REDIS_URL}|$REDIS_URL|g" iam_auth_k8s.yaml

# 应用Kubernetes配置
minikube kubectl -- apply -f iam_auth_k8s.yaml

echo "部署完成！版本: $VERSION"
