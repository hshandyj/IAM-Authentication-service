#!/bin/bash

# 获取版本号，如果没有设置则使用默认值
VERSION=${VERSION:-"latest"}

echo "使用版本号: $VERSION"

echo "部署Kubernetes..."

# 使用sed替换YAML文件中的版本号
sed -i "s|iam-auth-service:.*|iam-auth-service:$VERSION|g" iam_auth_k8s.yaml

# 应用Kubernetes配置
minikube kubectl -- apply -f iam_auth_k8s.yaml

echo "部署完成！版本: $VERSION"
