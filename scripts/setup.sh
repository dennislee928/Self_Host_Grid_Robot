#!/bin/bash

# Grid Trading Bot - 快速設置腳本

set -e

echo "================================"
echo "Grid Trading Bot - 快速設置"
echo "================================"
echo ""

# 檢查 Docker 是否安裝
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安裝，請先安裝 Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose 未安裝，請先安裝 Docker Compose"
    exit 1
fi

echo "✅ Docker 已安裝"

# 檢查 .env 檔案
if [ ! -f .env ]; then
    echo "📝 複製環境變數範例..."
    cp env.example .env
    echo "⚠️  請編輯 .env 檔案並填入您的 API 金鑰"
    echo ""
    read -p "按 Enter 繼續編輯 .env 檔案..." 
    ${EDITOR:-nano} .env
fi

echo "✅ 環境變數已配置"

# 建構 Docker 映像
echo ""
echo "🔨 建構 Docker 映像..."
docker-compose build

# 啟動服務
echo ""
echo "🚀 啟動服務..."
docker-compose up -d

# 等待資料庫啟動
echo ""
echo "⏳ 等待資料庫啟動..."
sleep 5

# 執行遷移
echo ""
echo "📊 執行資料庫遷移..."
docker-compose exec -T trader sh -c "goose -dir /home/trader/database/migrations postgres \"user=trader password=\$DB_PASSWORD dbname=grid_trading host=postgres sslmode=disable\" up" || true

echo ""
echo "================================"
echo "✅ 設置完成！"
echo "================================"
echo ""
echo "查看日誌: docker-compose logs -f trader"
echo "停止服務: docker-compose down"
echo ""


