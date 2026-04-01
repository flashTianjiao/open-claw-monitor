package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"openclaw-monitor/internal/config"
	"openclaw-monitor/internal/handlers"
	"openclaw-monitor/internal/services/cost_analysis"
	"openclaw-monitor/internal/services/gateway_monitor"
	"openclaw-monitor/internal/services/system_monitor"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	tokenPath := flag.String("token", "openclaw-token.json", "令牌文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 加载令牌
	token, err := config.LoadTokenFromFile(*tokenPath)
	if err != nil {
		log.Fatalf("加载令牌失败: %v", err)
	}

	// 初始化服务
	systemMonitor := system_monitor.NewSystemMonitor()
	gatewayMonitor := gateway_monitor.NewGatewayMonitor(cfg.OpenClaw.BaseURL, token)
	costAnalyzer := cost_analysis.NewCostAnalyzer(cfg.OpenClaw.BaseURL, token)

	// 初始化处理器
	apiHandler := handlers.NewAPIHandler(systemMonitor, gatewayMonitor, costAnalyzer)

	// 设置 Gin 路由
	r := gin.Default()

	// 配置 CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API 路由
	r.GET("/api/v1/health", apiHandler.HealthCheck)
	r.GET("/api/v1/system/metrics", apiHandler.GetSystemMetrics)
	r.GET("/api/v1/gateway/metrics", apiHandler.GetGatewayMetrics)
	r.GET("/api/v1/gateway/requests", apiHandler.GetGatewayRequests)
	r.GET("/api/v1/costs", apiHandler.GetCosts)

	// 默认路由
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "OpenClaw Monitor is running",
			"api":     "/api/v1",
		})
	})

	// 暂时移除静态文件服务，避免路由冲突
	// 静态文件服务将在后续版本中添加

	// 启动服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	// 优雅关闭
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	log.Printf("服务器启动成功，监听端口: %d", cfg.Server.Port)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("关闭服务器...")

	// 关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务器关闭失败: %v", err)
	}

	log.Println("服务器已关闭")
}
