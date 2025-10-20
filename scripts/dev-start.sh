#!/bin/bash

# Grid Trading Bot - 開發環境啟動腳本

set -e

echo "🚀 啟動 Grid Trading Bot 開發環境"

# 載入環境變數
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# 檢查必要的環境變數
if [ -z "$DB_PASSWORD" ]; then
    echo "❌ DB_PASSWORD 未設置"
    exit 1
fi

# 啟動 PostgreSQL (使用 Docker)
echo "📊 啟動 PostgreSQL..."
docker-compose up -d postgres

# 等待 PostgreSQL 就緒
echo "⏳ 等待資料庫啟動..."
sleep 3

# 執行遷移
echo "📝 執行資料庫遷移..."
make migrate-up || true

# 啟動應用程式
echo "🎯 啟動應用程式..."
go run ./cmd/trader


