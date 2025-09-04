#!/bin/bash

# KF2 Admin 启动脚本

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go 编译器，请先安装 Go 1.22+"
    exit 1
fi

# 检查 Go 版本
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.22"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "错误: 需要 Go 1.22+ 版本，当前版本: $GO_VERSION"
    exit 1
fi

# 设置环境变量
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0

echo "=== KF2 Admin 启动脚本 ==="
echo "Go 版本: $GO_VERSION"
echo ""

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "警告: 未找到 config.yaml 配置文件，将使用默认配置"
    echo "建议创建配置文件以自定义设置"
    echo ""
fi

# 安装依赖
echo "正在安装依赖..."
go mod tidy
go mod download

# 构建项目
echo "正在构建项目..."
if make build; then
    echo "构建成功！"
    echo ""
    
    # 运行项目
    echo "正在启动 KF2 Admin..."
    echo "访问地址: http://localhost:8080"
    echo "默认用户名: admin"
    echo "默认密码: admin123"
    echo ""
    echo "按 Ctrl+C 停止服务"
    echo ""
    
    ./bin/kf2-admin
else
    echo "构建失败！"
    exit 1
fi
