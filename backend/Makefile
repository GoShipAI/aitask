.PHONY: run build test clean swagger

# 运行服务
run:
	go run cmd/main.go

# 编译
build: swagger
	go build -o bin/aitask-backend cmd/main.go

# 测试
test:
	go test -v ./...

# 清理
clean:
	rm -rf bin/

# 生成 Swagger 文档
swagger:
	go install github.com/swaggo/swag/cmd/swag@latest
	swag init -g cmd/main.go -o docs

# 安装依赖
deps:
	go mod download
	go mod tidy

# 数据库迁移
migrate:
	go run cmd/main.go migrate
