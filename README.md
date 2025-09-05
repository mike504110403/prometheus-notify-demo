# Prometheus + Telegram 告警系統 Demo

這是一個完整的 Prometheus 監控 + Telegram 告警系統示範專案，使用 Docker Compose 快速部署，並包含 Go 語言撰寫的客制化告警訊息格式化服務。

## 🏗️ 系統架構

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Demo App      │    │   Prometheus    │    │  Alertmanager   │
│   (監控目標)    │───▶│   (指標收集)    │───▶│   (告警管理)    │
│   Port: 8081    │    │   Port: 9090    │    │   Port: 9093    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                        │
                                                        ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  Telegram Bot   │◀───│   Go Webhook    │◀───│   HTTP Webhook  │
│   (訊息接收)    │    │   (訊息格式化)  │    │   (告警轉發)    │
│                 │    │   Port: 8080    │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### 主要組件

- **Prometheus**: 指標收集和監控規則引擎
- **Alertmanager**: 告警路由和通知管理
- **Go Webhook 服務**: 客制化告警訊息格式化（支援繁體中文）
- **Demo 應用**: 提供監控指標的示範服務
- **Node Exporter**: 系統指標收集
- **Telegram Bot**: 發送告警通知

## 🚀 快速開始

### 1. 先決條件

- Docker & Docker Compose
- Telegram 帳號

### 2. 設置 Telegram Bot

1. 與 [@BotFather](https://t.me/BotFather) 對話建立新 Bot
2. 取得 Bot Token
3. 與 [@userinfobot](https://t.me/userinfobot) 對話取得您的 Chat ID

### 3. 環境配置

```bash
# 複製環境變數範本
cp env.example .env

# 編輯 .env 檔案，填入您的 Telegram 資訊
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here
```

### 4. 啟動服務

```bash
# 啟動所有服務
docker-compose up -d

# 查看服務狀態
docker-compose ps

# 查看日誌
docker-compose logs -f
```

## 📊 服務端點

### Prometheus (Port 9090)
- Web UI: http://localhost:9090
- 指標查詢和告警規則管理

### Demo 應用 (Port 8081)
- 主頁: http://localhost:8081
- 指標: http://localhost:8081/metrics
- 健康檢查: http://localhost:8081/health

### Webhook 服務 (Port 8080)
- 主頁: http://localhost:8080
- 指標: http://localhost:8080/metrics
- 健康檢查: http://localhost:8080/health

### Alertmanager (Port 9093)
- Web UI: http://localhost:9093
- 告警狀態和配置管理

## ⚠️ 測試告警

訪問 Demo 應用的測試端點來觸發不同類型的告警：

1. **模擬錯誤**: http://localhost:8081/simulate/error
2. **模擬慢請求**: http://localhost:8081/simulate/slow
3. **增加系統負載**: http://localhost:8081/simulate/load

## 📋 預定義告警規則

### 系統告警
- **HighCPUUsage**: CPU 使用率 > 80%（持續 2 分鐘）
- **HighMemoryUsage**: 記憶體使用率 > 85%（持續 2 分鐘）
- **DiskSpaceLow**: 磁碟使用率 > 90%（持續 1 分鐘）

### 應用告警
- **ServiceDown**: 服務無回應（持續 1 分鐘）
- **HighErrorRate**: HTTP 5xx 錯誤率 > 10%（持續 1 分鐘）
- **HighResponseTime**: 95% 請求回應時間 > 500ms（持續 2 分鐘）

## 🛠️ 客制化配置

### 修改告警規則
編輯 `prometheus/rules.yml` 檔案來新增或修改告警規則。

### 客制化 Telegram 訊息格式
修改 `webhook/main.go` 中的 `formatAlertMessage` 函數來調整訊息格式。

### 新增監控目標
在 `prometheus/prometheus.yml` 中新增 `scrape_configs` 來監控更多服務。

## 📁 專案結構

```
prometheus-notify-demo/
├── docker-compose.yml          # Docker Compose 配置
├── env.example                 # 環境變數範本
├── prometheus/
│   ├── prometheus.yml          # Prometheus 主配置
│   └── rules.yml              # 告警規則定義
├── alertmanager/
│   └── alertmanager.yml       # Alertmanager 配置
├── webhook/                   # Go Webhook 服務
│   ├── main.go               # 主程式
│   ├── go.mod               # Go 模組
│   └── Dockerfile           # Docker 映像檔
└── demo-app/                 # 示範應用
    ├── main.go              # 主程式
    ├── go.mod              # Go 模組
    └── Dockerfile          # Docker 映像檔
```

## 🔧 開發與除錯

### 查看服務日誌
```bash
# 查看所有服務日誌
docker-compose logs -f

# 查看特定服務日誌
docker-compose logs -f webhook
docker-compose logs -f prometheus
docker-compose logs -f demo-app
```

### 重新編譯服務
```bash
# 重新編譯並啟動特定服務
docker-compose up --build webhook

# 重新編譯所有服務
docker-compose up --build
```

### 停止和清理
```bash
# 停止所有服務
docker-compose down

# 停止並清理所有資料
docker-compose down -v
```

## 🎯 告警訊息範例

當告警觸發時，您將在 Telegram 收到如下格式的訊息：

```
🚨 Prometheus 告警通知

狀態: FIRING
群組: {alertname="HighCPUUsage"}

🔥 告警名稱: HighCPUUsage
摘要: 高 CPU 使用率告警
描述: 實例 localhost:9100 的 CPU 使用率已達到 85.2%，持續超過 2 分鐘
嚴重性: WARNING
服務: system
實例: localhost:9100
開始時間: 2024-01-15 14:30:25

📊 查看 Prometheus
```

## 🔗 相關連結

- [Prometheus 官方文檔](https://prometheus.io/docs/)
- [Alertmanager 官方文檔](https://prometheus.io/docs/alerting/latest/alertmanager/)
- [Telegram Bot API](https://core.telegram.org/bots/api)
- [Go Telegram Bot API](https://github.com/go-telegram-bot-api/telegram-bot-api)

## 📄 授權

MIT License
