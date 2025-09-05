#!/bin/bash

echo "🚀 啟動 Prometheus + Telegram 告警系統"
echo "=================================="

# 檢查 .env 檔案是否存在
if [ ! -f .env ]; then
    echo "❌ 錯誤: 找不到 .env 檔案"
    echo "請先複製 env.example 到 .env 並設定您的 Telegram 資訊："
    echo "  cp env.example .env"
    echo "  然後編輯 .env 檔案"
    exit 1
fi

# 檢查 Docker 是否運行
if ! docker info >/dev/null 2>&1; then
    echo "❌ 錯誤: Docker 未運行，請先啟動 Docker"
    exit 1
fi

echo "📋 檢查環境變數..."
source .env

if [ -z "$TELEGRAM_BOT_TOKEN" ] || [ "$TELEGRAM_BOT_TOKEN" = "your_bot_token_here" ]; then
    echo "❌ 錯誤: 請在 .env 檔案中設定有效的 TELEGRAM_BOT_TOKEN"
    exit 1
fi

if [ -z "$TELEGRAM_CHAT_ID" ] || [ "$TELEGRAM_CHAT_ID" = "your_chat_id_here" ]; then
    echo "❌ 錯誤: 請在 .env 檔案中設定有效的 TELEGRAM_CHAT_ID"
    exit 1
fi

echo "✅ 環境變數檢查完成"

echo "🐳 啟動 Docker 容器..."
docker-compose up -d

echo "⏳ 等待服務啟動..."
sleep 10

echo "🔍 檢查服務狀態..."
docker-compose ps

echo ""
echo "🎉 系統啟動完成！"
echo ""
echo "📊 服務端點："
echo "  - Prometheus:     http://localhost:9090"
echo "  - Demo 應用:      http://localhost:8081"
echo "  - Webhook 服務:   http://localhost:8080"
echo "  - Alertmanager:   http://localhost:9093"
echo ""
echo "⚠️  測試告警："
echo "  - 模擬錯誤:       http://localhost:8081/simulate/error"
echo "  - 模擬慢請求:     http://localhost:8081/simulate/slow"
echo "  - 增加系統負載:   http://localhost:8081/simulate/load"
echo ""
echo "📝 查看日誌: docker-compose logs -f"
echo "⏹️  停止服務: docker-compose down"
echo ""
