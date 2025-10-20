.PHONY: help build run test clean docker-build docker-up docker-down docker-logs migrate-up migrate-down lint fmt

# 預設目標
help:
	@echo "Grid Trading Bot - Makefile Commands"
	@echo ""
	@echo "Development:"
	@echo "  make build          - 編譯應用程式"
	@echo "  make run            - 執行應用程式"
	@echo "  make test           - 執行測試"
	@echo "  make lint           - 執行程式碼檢查"
	@echo "  make fmt            - 格式化程式碼"
	@echo ""
	@echo "Database:"
	@echo "  make migrate-up     - 執行資料庫遷移（向上）"
	@echo "  make migrate-down   - 回滾資料庫遷移（向下）"
	@echo ""
	@echo "Docker:"
	@echo "  make docker-build   - 建構 Docker 映像"
	@echo "  make docker-up      - 啟動 Docker 容器"
	@echo "  make docker-down    - 停止 Docker 容器"
	@echo "  make docker-logs    - 查看 Docker 日誌"
	@echo ""
	@echo "Utility:"
	@echo "  make clean          - 清理建構產出"

# 編譯應用程式
build:
	@echo "Building application..."
	go build -o bin/trader ./cmd/trader

# 執行應用程式
run:
	@echo "Running application..."
	go run ./cmd/trader

# 執行測試
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...

# 執行測試並顯示覆蓋率
test-coverage: test
	@echo "Generating coverage report..."
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

# 程式碼檢查
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

# 格式化程式碼
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@which goimports > /dev/null || (echo "Installing goimports..." && go install golang.org/x/tools/cmd/goimports@latest)
	goimports -w .

# 資料庫遷移（向上）
migrate-up:
	@echo "Running database migrations..."
	@which goose > /dev/null || (echo "Installing goose..." && go install github.com/pressly/goose/v3/cmd/goose@latest)
	@if [ -z "$(DB_PASSWORD)" ]; then \
		echo "Error: DB_PASSWORD environment variable not set"; \
		exit 1; \
	fi
	goose -dir database/migrations postgres "user=trader password=$(DB_PASSWORD) dbname=grid_trading host=localhost sslmode=disable" up

# 資料庫遷移（向下）
migrate-down:
	@echo "Rolling back database migration..."
	@which goose > /dev/null || (echo "Installing goose..." && go install github.com/pressly/goose/v3/cmd/goose@latest)
	@if [ -z "$(DB_PASSWORD)" ]; then \
		echo "Error: DB_PASSWORD environment variable not set"; \
		exit 1; \
	fi
	goose -dir database/migrations postgres "user=trader password=$(DB_PASSWORD) dbname=grid_trading host=localhost sslmode=disable" down

# 查看遷移狀態
migrate-status:
	@echo "Checking migration status..."
	@which goose > /dev/null || (echo "Installing goose..." && go install github.com/pressly/goose/v3/cmd/goose@latest)
	@if [ -z "$(DB_PASSWORD)" ]; then \
		echo "Error: DB_PASSWORD environment variable not set"; \
		exit 1; \
	fi
	goose -dir database/migrations postgres "user=trader password=$(DB_PASSWORD) dbname=grid_trading host=localhost sslmode=disable" status

# Docker - 建構映像
docker-build:
	@echo "Building Docker image..."
	docker-compose build

# Docker - 啟動容器
docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d

# Docker - 停止容器
docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

# Docker - 查看日誌
docker-logs:
	@echo "Showing Docker logs..."
	docker-compose logs -f trader

# Docker - 重新建構並啟動
docker-restart: docker-down docker-build docker-up

# 安裝依賴
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# 更新依賴
update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

# 清理建構產出
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f trader
	rm -f coverage.txt coverage.html
	rm -rf logs/*.log

# 開發環境設置
dev-setup:
	@echo "Setting up development environment..."
	@cp env.example .env
	@echo "Please edit .env file with your API keys"
	@echo "Then run: make docker-up && make migrate-up"

# 生產環境建構
prod-build:
	@echo "Building for production..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/trader-linux-amd64 ./cmd/trader
	@echo "Production binary created: bin/trader-linux-amd64"


