package gateway_monitor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GatewayMonitor Gateway 监控服务
type GatewayMonitor struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewGatewayMonitor 创建 Gateway 监控服务实例
func NewGatewayMonitor(baseURL, token string) *GatewayMonitor {
	return &GatewayMonitor{
		baseURL: baseURL,
		token:   token,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GatewayMetrics Gateway 指标
type GatewayMetrics struct {
	TotalRequests  int           `json:"totalRequests"`
	SuccessRate    float64       `json:"successRate"`
	AverageLatency float64       `json:"averageLatency"`
	Agents         []AgentInfo   `json:"agents"`
	RiskHits       int           `json:"riskHits"`
}

// AgentInfo Agent 信息
type AgentInfo struct {
	Name           string  `json:"name"`
	Requests       int     `json:"requests"`
	SuccessRate    float64 `json:"successRate"`
	AverageLatency float64 `json:"averageLatency"`
}

// GatewayRequest Gateway 请求信息
type GatewayRequest struct {
	ID            string    `json:"id"`
	Agent         string    `json:"agent"`
	Model         string    `json:"model"`
	PromptTokens  int       `json:"promptTokens"`
	CompletionTokens int     `json:"completionTokens"`
	TotalTokens   int       `json:"totalTokens"`
	Latency       float64   `json:"latency"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
}

// GetGatewayMetrics 获取 Gateway 指标
func (gm *GatewayMonitor) GetGatewayMetrics() (*GatewayMetrics, error) {
	// 构建请求
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/gateway/metrics", gm.baseURL), nil)
	if err != nil {
		return nil, err
	}

	// 添加认证头
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", gm.token))

	// 发送请求
	resp, err := gm.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 调用失败: %s", string(body))
	}

	// 解析响应
	var metrics GatewayMetrics
	if err := json.Unmarshal(body, &metrics); err != nil {
		return nil, err
	}

	return &metrics, nil
}

// GetGatewayRequests 获取 Gateway 请求
func (gm *GatewayMonitor) GetGatewayRequests() ([]GatewayRequest, error) {
	// 构建请求
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/gateway/requests", gm.baseURL), nil)
	if err != nil {
		return nil, err
	}

	// 添加认证头
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", gm.token))

	// 发送请求
	resp, err := gm.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 调用失败: %s", string(body))
	}

	// 解析响应
	var requests []GatewayRequest
	if err := json.Unmarshal(body, &requests); err != nil {
		return nil, err
	}

	return requests, nil
}
