package main

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// AlertManager 告警結構
type Alert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	GeneratorURL string            `json:"generatorURL"`
}

type AlertManagerPayload struct {
	Version           string            `json:"version"`
	GroupKey          string            `json:"groupKey"`
	Status            string            `json:"status"`
	Receiver          string            `json:"receiver"`
	GroupLabels       map[string]string `json:"groupLabels"`
	CommonLabels      map[string]string `json:"commonLabels"`
	CommonAnnotations map[string]string `json:"commonAnnotations"`
	ExternalURL       string            `json:"externalURL"`
	Alerts            []Alert           `json:"alerts"`
}

// Prometheus 指標
var (
	alertsReceived = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "webhook_alerts_received_total",
			Help: "收到的告警總數",
		},
		[]string{"status", "severity"},
	)

	alertsSent = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "webhook_alerts_sent_total",
			Help: "發送到 Telegram 的告警總數",
		},
		[]string{"success"},
	)
)

func init() {
	prometheus.MustRegister(alertsReceived)
	prometheus.MustRegister(alertsSent)
}

type WebhookServer struct {
	bot         *tgbotapi.BotAPI
	chatID      int64
	sentAlerts  map[string]time.Time // 記錄已發送的告警
	alertsMutex sync.RWMutex         // 保護 sentAlerts map
}

func NewWebhookServer(botToken string, chatID int64) (*WebhookServer, error) {
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create Telegram bot: %v", err)
	}

	log.Printf("已授權 Telegram Bot: %s", bot.Self.UserName)

	return &WebhookServer{
		bot:        bot,
		chatID:     chatID,
		sentAlerts: make(map[string]time.Time),
	}, nil
}

// 格式化告警訊息為 Telegram 格式
func (ws *WebhookServer) formatAlertMessage(payload AlertManagerPayload) string {
	var buffer bytes.Buffer

	// 表情符號映射
	statusEmoji := map[string]string{
		"firing":   "🚨",
		"resolved": "✅",
	}

	severityEmoji := map[string]string{
		"critical": "🔥",
		"warning":  "⚠️",
		"info":     "ℹ️",
	}

	emoji := statusEmoji[payload.Status]
	if emoji == "" {
		emoji = "📢"
	}

	buffer.WriteString(fmt.Sprintf("%s *Prometheus 告警通知*\n\n", emoji))
	buffer.WriteString(fmt.Sprintf("*狀態:* %s\n", strings.ToUpper(payload.Status)))
	buffer.WriteString(fmt.Sprintf("*群組:* %s\n\n", payload.GroupKey))

	for i, alert := range payload.Alerts {
		if i > 0 {
			buffer.WriteString("\n---\n\n")
		}

		// 取得嚴重性等級
		severity := alert.Labels["severity"]
		if severity == "" {
			severity = "info"
		}

		sevEmoji := severityEmoji[severity]
		if sevEmoji == "" {
			sevEmoji = "📍"
		}

		buffer.WriteString(fmt.Sprintf("%s *告警名稱:* %s\n", sevEmoji, alert.Labels["alertname"]))

		// 顯示摘要
		if summary := alert.Annotations["summary"]; summary != "" {
			buffer.WriteString(fmt.Sprintf("*摘要:* %s\n", summary))
		}

		// 顯示詳細描述
		if description := alert.Annotations["description"]; description != "" {
			buffer.WriteString(fmt.Sprintf("*描述:* %s\n", description))
		}

		// 顯示嚴重性
		buffer.WriteString(fmt.Sprintf("*嚴重性:* %s\n", strings.ToUpper(severity)))

		// 顯示服務名稱
		if service := alert.Labels["service"]; service != "" {
			buffer.WriteString(fmt.Sprintf("*服務:* %s\n", service))
		}

		// 顯示實例
		if instance := alert.Labels["instance"]; instance != "" {
			buffer.WriteString(fmt.Sprintf("*實例:* %s\n", instance))
		}

		// 顯示時間
		if payload.Status == "firing" {
			buffer.WriteString(fmt.Sprintf("*開始時間:* %s\n", alert.StartsAt.Format("2006-01-02 15:04:05")))
		} else if payload.Status == "resolved" {
			buffer.WriteString(fmt.Sprintf("*解決時間:* %s\n", alert.EndsAt.Format("2006-01-02 15:04:05")))
		}

		// 顯示其他重要標籤
		for key, value := range alert.Labels {
			if key != "alertname" && key != "severity" && key != "service" && key != "instance" {
				buffer.WriteString(fmt.Sprintf("*%s:* %s\n", strings.Title(key), value))
			}
		}
	}

	// 添加 Prometheus 連結（確保總是顯示）
	prometheusURL := "http://localhost:9090"

	// 嘗試多種連結格式
	buffer.WriteString(fmt.Sprintf("\n\n[📊 Prometheus 主控台](%s)", prometheusURL))
	buffer.WriteString(fmt.Sprintf("\n[⚠️ 告警狀態頁面](%s/alerts)", prometheusURL))

	// 同時提供純文字連結（最可靠的方式）
	buffer.WriteString(fmt.Sprintf("\n\n🔗 直接連結："))
	buffer.WriteString(fmt.Sprintf("\n• Prometheus: %s", prometheusURL))
	buffer.WriteString(fmt.Sprintf("\n• 告警頁面: %s/alerts", prometheusURL))

	// 如果有外部 URL，也顯示
	if payload.ExternalURL != "" {
		buffer.WriteString(fmt.Sprintf("\n• 原始連結: %s", payload.ExternalURL))
	}

	return buffer.String()
}

// 生成告警的唯一標識
func (ws *WebhookServer) generateAlertKey(alert Alert) string {
	key := fmt.Sprintf("%s-%s-%s-%s",
		alert.Labels["alertname"],
		alert.Labels["instance"],
		alert.Labels["severity"],
		alert.Status)
	return fmt.Sprintf("%x", md5.Sum([]byte(key)))
}

// 檢查告警是否應該發送（去重邏輯）
func (ws *WebhookServer) shouldSendAlert(alert Alert) bool {
	ws.alertsMutex.RLock()
	defer ws.alertsMutex.RUnlock()

	key := ws.generateAlertKey(alert)
	lastSent, exists := ws.sentAlerts[key]

	// 如果告警從未發送過，或者距離上次發送已超過 30 分鐘，則發送
	if !exists || time.Since(lastSent) > 30*time.Minute {
		return true
	}

	return false
}

// 記錄已發送的告警
func (ws *WebhookServer) markAlertSent(alert Alert) {
	ws.alertsMutex.Lock()
	defer ws.alertsMutex.Unlock()

	key := ws.generateAlertKey(alert)
	ws.sentAlerts[key] = time.Now()

	// 清理超過 24 小時的記錄
	for k, t := range ws.sentAlerts {
		if time.Since(t) > 24*time.Hour {
			delete(ws.sentAlerts, k)
		}
	}
}

func (ws *WebhookServer) webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "只允許 POST 請求", http.StatusMethodNotAllowed)
		return
	}

	var payload AlertManagerPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		log.Printf("解析 JSON 失敗: %v", err)
		http.Error(w, "無效的 JSON", http.StatusBadRequest)
		return
	}

	log.Printf("收到告警: 狀態=%s, 告警數量=%d", payload.Status, len(payload.Alerts))

	// 篩選需要發送的告警（去重）
	var alertsToSend []Alert
	for _, alert := range payload.Alerts {
		severity := alert.Labels["severity"]
		if severity == "" {
			severity = "unknown"
		}
		alertsReceived.WithLabelValues(payload.Status, severity).Inc()

		// 檢查是否應該發送此告警
		if ws.shouldSendAlert(alert) {
			alertsToSend = append(alertsToSend, alert)
			ws.markAlertSent(alert)
		} else {
			log.Printf("跳過重複告警: %s (實例: %s)", alert.Labels["alertname"], alert.Labels["instance"])
		}
	}

	// 如果沒有需要發送的告警，直接返回
	if len(alertsToSend) == 0 {
		log.Printf("所有告警都已發送過，跳過此次通知")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("SKIPPED"))
		return
	}

	// 建立只包含需要發送告警的新 payload
	filteredPayload := payload
	filteredPayload.Alerts = alertsToSend

	// 格式化並發送訊息
	message := ws.formatAlertMessage(filteredPayload)

	msg := tgbotapi.NewMessage(ws.chatID, message)
	msg.ParseMode = "Markdown"
	msg.DisableWebPagePreview = false

	_, err := ws.bot.Send(msg)
	if err != nil {
		log.Printf("發送 Telegram 訊息失敗: %v", err)
		alertsSent.WithLabelValues("false").Inc()
		http.Error(w, "發送訊息失敗", http.StatusInternalServerError)
		return
	}

	alertsSent.WithLabelValues("true").Inc()
	log.Printf("成功發送告警訊息到 Telegram")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (ws *WebhookServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN 環境變數是必需的")
	}

	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
	if chatIDStr == "" {
		log.Fatal("TELEGRAM_CHAT_ID 環境變數是必需的")
	}

	var chatID int64
	if _, err := fmt.Sscanf(chatIDStr, "%d", &chatID); err != nil {
		log.Fatalf("無效的 TELEGRAM_CHAT_ID: %v", err)
	}

	server, err := NewWebhookServer(botToken, chatID)
	if err != nil {
		log.Fatal(err)
	}

	// 設置路由
	http.HandleFunc("/webhook", server.webhookHandler)
	http.HandleFunc("/health", server.healthHandler)
	http.Handle("/metrics", promhttp.Handler())

	// 根路徑顯示服務資訊
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `
		<html>
		<head><title>Prometheus Telegram Webhook</title></head>
		<body>
			<h1>🤖 Prometheus Telegram Webhook 服務</h1>
			<p>此服務將 Prometheus 告警轉發到 Telegram。</p>
			<ul>
				<li><a href="/health">健康檢查</a></li>
				<li><a href="/metrics">Prometheus 指標</a></li>
			</ul>
			<p>POST 到 <code>/webhook</code> 來接收告警。</p>
		</body>
		</html>
		`
		w.Write([]byte(html))
	})

	port := ":8080"
	log.Printf("🚀 Webhook 服務啟動在 http://localhost%s", port)
	log.Printf("📊 指標端點: http://localhost%s/metrics", port)
	log.Printf("🔍 健康檢查: http://localhost%s/health", port)
	log.Printf("🤖 Bot 用戶名: %s", server.bot.Self.UserName)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
