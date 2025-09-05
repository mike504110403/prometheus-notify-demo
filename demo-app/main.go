package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Prometheus 指標定義
var (
	// HTTP 請求計數器
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "demo_app_http_requests_total",
			Help: "HTTP 請求總數",
		},
		[]string{"method", "endpoint", "status"},
	)

	// HTTP 請求持續時間
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "demo_app_http_request_duration_seconds",
			Help:    "HTTP 請求持續時間（秒）",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// 當前活躍用戶數（模擬）
	activeUsers = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "demo_app_active_users",
			Help: "當前活躍用戶數",
		},
	)

	// 業務指標 - 訂單處理數
	ordersProcessed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "demo_app_orders_processed_total",
			Help: "處理的訂單總數",
		},
		[]string{"status"},
	)

	// 系統負載（模擬）
	systemLoad = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "demo_app_system_load",
			Help: "系統負載（模擬）",
		},
	)
)

func init() {
	// 註冊指標
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(activeUsers)
	prometheus.MustRegister(ordersProcessed)
	prometheus.MustRegister(systemLoad)
}

// 中間件：記錄 HTTP 指標
func prometheusMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// 創建回應寫入器來捕獲狀態碼
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// 處理請求
		next.ServeHTTP(rw, r)

		// 記錄指標
		duration := time.Since(start).Seconds()
		endpoint := r.URL.Path
		method := r.Method
		status := strconv.Itoa(rw.statusCode)

		httpRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
		httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// 處理器函數
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// 模擬隨機延遲
	delay := time.Duration(rand.Intn(100)) * time.Millisecond
	time.Sleep(delay)

	html := `
	<html>
	<head>
		<title>Prometheus Demo App</title>
		<style>
			body { font-family: Arial, sans-serif; margin: 40px; }
			.container { max-width: 800px; }
			.endpoint { margin: 20px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
			.button { display: inline-block; padding: 10px 20px; margin: 5px; background: #007cba; color: white; text-decoration: none; border-radius: 3px; }
			.button:hover { background: #005a87; }
			.error { background: #dc3545; }
			.slow { background: #ffc107; color: black; }
		</style>
	</head>
	<body>
		<div class="container">
			<h1>🚀 Prometheus Demo 應用程式</h1>
			<p>這是一個示範應用程式，用於測試 Prometheus 監控和告警功能。</p>
			
			<div class="endpoint">
				<h3>📊 監控端點</h3>
				<a href="/metrics" class="button">查看 Prometheus 指標</a>
				<a href="/health" class="button">健康檢查</a>
			</div>

			<div class="endpoint">
				<h3>💼 業務功能</h3>
				<a href="/api/users" class="button">用戶列表</a>
				<a href="/api/orders" class="button">訂單處理</a>
				<a href="/api/stats" class="button">統計資料</a>
			</div>

			<div class="endpoint">
				<h3>⚠️ 測試告警</h3>
				<a href="/simulate/error" class="button error">模擬錯誤 (500)</a>
				<a href="/simulate/slow" class="button slow">模擬慢請求</a>
				<a href="/simulate/load" class="button">增加系統負載</a>
			</div>

			<div class="endpoint">
				<h3>📈 當前狀態</h3>
				<p>點擊上方按鈕來生成不同類型的指標和告警。</p>
				<p>監控系統會根據 prometheus/rules.yml 中定義的規則觸發告警。</p>
			</div>
		</div>
	</body>
	</html>
	`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	// 模擬用戶數據
	users := []string{"Alice", "Bob", "Charlie", "Diana", "Eve"}

	// 隨機更新活躍用戶數
	activeUsers.Set(float64(rand.Intn(100) + 10))

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"users": %v, "total": %d}`, users, len(users))
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	// 模擬訂單處理
	success := rand.Float32() > 0.1 // 90% 成功率

	if success {
		ordersProcessed.WithLabelValues("success").Inc()
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "success", "order_id": "12345"}`))
	} else {
		ordersProcessed.WithLabelValues("failed").Inc()
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"status": "error", "message": "訂單處理失敗"}`))
	}
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{
		"active_users": %d,
		"orders_today": %d,
		"system_load": %.2f,
		"uptime": "2h 15m"
	}`, rand.Intn(100), rand.Intn(500), rand.Float64()*2)
}

// 測試端點 - 模擬錯誤
func simulateErrorHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte("模擬的 500 錯誤"))
}

// 測試端點 - 模擬慢請求
func simulateSlowHandler(w http.ResponseWriter, r *http.Request) {
	// 模擬 1-3 秒的慢請求
	delay := time.Duration(rand.Intn(3000)+1000) * time.Millisecond
	time.Sleep(delay)

	w.Write([]byte(fmt.Sprintf("慢請求完成，延遲: %v", delay)))
}

// 測試端點 - 增加系統負載
func simulateLoadHandler(w http.ResponseWriter, r *http.Request) {
	// 模擬高 CPU 使用
	load := rand.Float64()*2 + 1
	systemLoad.Set(load)

	// 模擬一些 CPU 密集操作
	start := time.Now()
	for time.Since(start) < 100*time.Millisecond {
		// 空循環來消耗 CPU
	}

	w.Write([]byte(fmt.Sprintf("系統負載已增加到: %.2f", load)))
}

// 背景任務 - 生成模擬指標
func generateMetrics() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 隨機更新活躍用戶數
			activeUsers.Set(float64(rand.Intn(50) + 20))

			// 隨機更新系統負載
			load := rand.Float64() * 1.5
			systemLoad.Set(load)

			// 隨機處理一些訂單
			if rand.Float32() > 0.7 {
				ordersProcessed.WithLabelValues("success").Inc()
			}

			log.Printf("更新指標: 活躍用戶=%d, 系統負載=%.2f",
				int(rand.Intn(50)+20), load)
		}
	}
}

func main() {
	// 啟動背景指標生成
	go generateMetrics()

	// 設置路由
	mux := http.NewServeMux()

	// 主要端點
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/health", healthHandler)
	// 普羅米修斯指標端點
	mux.Handle("/metrics", promhttp.Handler())

	// API 端點
	mux.HandleFunc("/api/users", usersHandler)
	mux.HandleFunc("/api/orders", ordersHandler)
	mux.HandleFunc("/api/stats", statsHandler)

	// 測試端點
	mux.HandleFunc("/simulate/error", simulateErrorHandler)
	mux.HandleFunc("/simulate/slow", simulateSlowHandler)
	mux.HandleFunc("/simulate/load", simulateLoadHandler)

	// 使用 Prometheus 中間件
	handler := prometheusMiddleware(mux)

	port := ":8081"
	log.Printf("🎯 Demo 應用程式啟動在 http://localhost%s", port)
	log.Printf("📊 指標端點: http://localhost%s/metrics", port)
	log.Printf("🔍 健康檢查: http://localhost%s/health", port)

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatal(err)
	}
}
