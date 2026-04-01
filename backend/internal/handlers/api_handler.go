package handlers

import (
	"net/http"

	"openclaw-monitor/internal/services/cost_analysis"
	"openclaw-monitor/internal/services/gateway_monitor"
	"openclaw-monitor/internal/services/system_monitor"

	"github.com/gin-gonic/gin" // 确保在项目根目录运行 go mod tidy 来下载依赖
)

// APIHandler API 处理器
type APIHandler struct {
	systemMonitor  *system_monitor.SystemMonitor
	gatewayMonitor *gateway_monitor.GatewayMonitor
	costAnalyzer   *cost_analysis.CostAnalyzer
}

// NewAPIHandler 创建 API 处理器实例
func NewAPIHandler(systemMonitor *system_monitor.SystemMonitor, gatewayMonitor *gateway_monitor.GatewayMonitor, costAnalyzer *cost_analysis.CostAnalyzer) *APIHandler {
	return &APIHandler{
		systemMonitor:  systemMonitor,
		gatewayMonitor: gatewayMonitor,
		costAnalyzer:   costAnalyzer,
	}
}

// HealthCheck 健康检查
func (h *APIHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "OpenClaw Monitor is running",
	})
}

// GetSystemMetrics 获取系统指标
func (h *APIHandler) GetSystemMetrics(c *gin.Context) {
	metrics, err := h.systemMonitor.GetSystemMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取系统指标失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// GetGatewayMetrics 获取 Gateway 指标
func (h *APIHandler) GetGatewayMetrics(c *gin.Context) {
	metrics, err := h.gatewayMonitor.GetGatewayMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取 Gateway 指标失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// GetGatewayRequests 获取 Gateway 请求
func (h *APIHandler) GetGatewayRequests(c *gin.Context) {
	requests, err := h.gatewayMonitor.GetGatewayRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取 Gateway 请求失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, requests)
}

// GetCosts 获取成本信息
func (h *APIHandler) GetCosts(c *gin.Context) {
	costs, err := h.costAnalyzer.GetCosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取成本信息失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, costs)
}
