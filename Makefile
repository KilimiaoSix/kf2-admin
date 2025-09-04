.PHONY: build run clean test

# 构建可执行文件
build:
	@echo "Building kf2-admin..."
	@mkdir -p bin
	go build -ldflags="-s -w" -o bin/kf2-admin cmd/kf2-admin/main.go
	@echo "Build complete: bin/kf2-admin"

# 运行程序
run:
	@echo "Running kf2-admin..."
	go run cmd/kf2-admin/main.go

# 清理构建文件
clean:
	@echo "Cleaning build files..."
	@rm -rf bin/
	@go clean
	@echo "Clean complete"

# 运行测试
test:
	@echo "Running tests..."
	go test ./...

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# 开发模式运行（带热重载）
dev:
	@echo "Running in development mode..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found, install with: go install github.com/cosmtrek/air@latest"; \
		go run cmd/kf2-admin/main.go; \
	fi
