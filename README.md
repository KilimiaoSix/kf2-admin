# KF2 Admin - Killing Floor 2 管理后台

一个用 Go 语言开发的轻量级 Killing Floor 2 服务器管理后台，专为资源有限的 VPS 环境设计。

## 特性

- 🚀 **低资源占用**: 常驻内存 < 20MB
- 🎮 **服务器控制**: 一键启动/停止 KF2 服务器
- 🗺️ **地图管理**: 自动扫描和管理地图循环
- 🔒 **安全可靠**: BasicAuth 认证 + 审计日志
- 📱 **响应式界面**: 现代化的黑底白字 UI 设计
- 🗄️ **SQLite 存储**: 无需额外数据库服务

## 系统要求

- Go 1.22+
- Linux 系统（推荐 Ubuntu 20.04+）
- 至少 50MB 可用磁盘空间
- 至少 64MB 可用内存

## 快速开始

### 1. 克隆项目

```bash
git clone <your-repo-url>
cd kf2-admin
```

### 2. 安装依赖

```bash
make deps
```

### 3. 配置

编辑 `config.yaml` 文件，设置你的 KF2 服务器路径：

```yaml
kf2:
  install_path: "/opt/steam/kf2"  # 你的 KF2 安装路径
  maps_path: "/opt/steam/kf2/KFGame/BrewedPC/Maps"
  config_path: "/opt/steam/kf2/KFGame/Config/PCServer-KFGame.ini"
  executable: "Binaries/Win64/KFServer.exe"
```

### 4. 构建

```bash
make build
```

### 5. 运行

```bash
# 开发模式
make run

# 或者直接运行二进制文件
./bin/kf2-admin

# 指定配置文件
./bin/kf2-admin -config /path/to/config.yaml

# 指定端口
./bin/kf2-admin -port 9090
```

### 6. 访问

打开浏览器访问 `http://localhost:8080`

默认登录凭据：
- 用户名: `admin`
- 密码: `admin123`

## 使用说明

### 服务器控制

- **Start Server**: 使用默认设置启动 KF2 服务器
- **Stop Server**: 优雅停止 KF2 服务器
- **Quick Start**: 自定义地图、端口、玩家数量等参数启动

### 地图管理

- 自动扫描 `BrewedPC/Maps/` 目录下的地图文件
- 区分官方地图和自定义地图
- 管理地图循环配置

### 状态监控

- 实时显示服务器运行状态
- 显示进程 PID、端口、启动时间等信息
- 自动刷新状态

## 部署

### systemd 服务

创建 `/etc/systemd/system/kf2-admin.service`:

```ini
[Unit]
Description=KF2 Admin
After=network.target

[Service]
Type=simple
User=kf2
WorkingDirectory=/opt/kf2-admin
ExecStart=/opt/kf2-admin/bin/kf2-admin
Restart=always
RestartSec=5
Environment=HOME=/opt/kf2-admin

[Install]
WantedBy=multi-user.target
```

启用并启动服务：

```bash
sudo systemctl daemon-reload
sudo systemctl enable kf2-admin
sudo systemctl start kf2-admin
sudo systemctl status kf2-admin
```

### Docker 部署

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o kf2-admin cmd/kf2-admin/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/kf2-admin .
COPY config.yaml .
EXPOSE 8080
CMD ["./kf2-admin"]
```

## 配置说明

### 服务器配置

- `port`: HTTP 服务监听端口
- `read_timeout`: 读取超时时间（秒）
- `write_timeout`: 写入超时时间（秒）
- `idle_timeout`: 空闲超时时间（秒）

### KF2 配置

- `install_path`: KF2 服务器安装路径
- `maps_path`: 地图文件路径
- `config_path`: 配置文件路径
- `executable`: 服务器可执行文件
- `default_port`: 默认游戏端口
- `default_map`: 默认地图
- `max_players`: 最大玩家数
- `max_monsters`: 最大怪物数

### 认证配置

- `username`: 管理后台用户名
- `password`: 管理后台密码

## 开发

### 项目结构

```
kf2-admin/
├── cmd/kf2-admin/          # 主程序入口
├── internal/                # 内部包
│   ├── config/             # 配置管理
│   ├── server/             # HTTP 服务器
│   ├── store/              # 数据存储
│   └── kf2/                # KF2 服务器管理
├── web/                    # 前端资源
│   ├── templates/          # HTML 模板
│   └── static/             # 静态文件
├── config.yaml             # 配置文件
├── Makefile                # 构建脚本
└── README.md               # 说明文档
```

### 常用命令

```bash
# 安装依赖
make deps

# 构建
make build

# 运行
make run

# 开发模式（需要安装 air）
make dev

# 测试
make test

# 清理
make clean
```

## 故障排除

### 常见问题

1. **端口被占用**
   ```bash
   sudo netstat -tlnp | grep :8080
   sudo kill -9 <PID>
   ```

2. **权限不足**
   ```bash
   sudo chown -R kf2:kf2 /opt/kf2-admin
   sudo chmod +x /opt/kf2-admin/bin/kf2-admin
   ```

3. **数据库锁定**
   ```bash
   rm -f kf2-admin.db-shm kf2-admin.db-wal
   ```

### 日志查看

```bash
# systemd 日志
sudo journalctl -u kf2-admin -f

# 应用日志
tail -f /var/log/kf2-admin.log
```

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 更新日志

### v1.0.0
- 初始版本发布
- 基本的服务器控制功能
- 地图管理功能
- Web 管理界面
