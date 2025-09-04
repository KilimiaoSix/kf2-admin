#!/bin/bash

# KF2 Admin 演示脚本

echo "=== KF2 Admin 项目演示 ==="
echo "作者: kilimiao"
echo "许可证: GPL-3.0"
echo ""
echo ""

# 显示项目结构
echo "📁 项目结构:"
tree -I 'bin|.git|.idea' 2>/dev/null || find . -type f -name "*.go" -o -name "*.html" -o -name "*.css" -o -name "*.yaml" -o -name "*.md" -o -name "*.sh" | grep -v bin | sort

echo ""
echo "🔧 构建项目:"
make build

echo ""
echo "📊 文件大小信息:"
ls -lh bin/kf2-admin

echo ""
echo "🧪 运行测试:"
go test ./...

echo ""
echo "📋 配置信息:"
echo "默认端口: 8080"
echo "默认用户名: admin"
echo "默认密码: admin123"
echo "数据库文件: kf2-admin.db"

echo ""
echo "🚀 启动说明:"
echo "1. 编辑 config.yaml 设置 KF2 服务器路径"
echo "2. 运行: ./bin/kf2-admin"
echo "3. 访问: http://localhost:8080"
echo "4. 使用默认凭据登录"

echo ""
echo "📚 更多信息请查看 README.md"
echo ""
echo "📄 许可证: GNU General Public License v3.0 (GPL-3.0)"
echo "   查看完整许可证: cat LICENSE"
echo ""
echo "👨‍💻 作者: kilimiao"
echo "🌐 GitHub: https://github.com/kilimiao"
