package cost_analysis

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CostAnalyzer 成本分析服务
type CostAnalyzer struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewCostAnalyzer 创建成本分析服务实例
func NewCostAnalyzer(baseURL, token string) *CostAnalyzer {
	return &CostAnalyzer{
		baseURL: baseURL,
		token:   token,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CostInfo 成本信息
type CostInfo struct {
	TotalTokens      int       `json:"totalTokens"`
	PromptTokens     int       `json:"promptTokens"`
	CompletionTokens int       `json:"completionTokens"`
	EstimatedCost    float64   `json:"estimatedCost"`
	Currency         string    `json:"currency"`
	Period           string    `json:"period"`
	StartTimestamp   time.Time `json:"startTimestamp"`
	EndTimestamp     time.Time `json:"endTimestamp"`
}

// AgentCostInfo Agent 成本信息
type AgentCostInfo struct {
	Agent            string    `json:"agent"`
	TotalTokens      int       `json:"totalTokens"`
	PromptTokens     int       `json:"promptTokens"`
	CompletionTokens int       `json:"completionTokens"`
	EstimatedCost    float64   `json:"estimatedCost"`
	Currency         string    `json:"currency"`
	Period           string    `json:"period"`
	StartTimestamp   time.Time `json:"startTimestamp"`
	EndTimestamp     time.Time `json:"endTimestamp"`
}

// GetCosts 获取成本信息
func (ca *CostAnalyzer) GetCosts() (*CostInfo, error) {
	// 构建请求
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/gateway/costs", ca.baseURL), nil)
	if err != nil {
		return nil, err
	}

	// 添加认证头
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", ca.token))

	// 发送请求
	resp, err := ca.client.Do(req)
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
	var costInfo CostInfo
	if err := json.Unmarshal(body, &costInfo); err != nil {
		return nil, err
	}

	return &costInfo, nil
}

// GetAgentCosts 获取 Agent 成本信息
func (ca *CostAnalyzer) GetAgentCosts() ([]AgentCostInfo, error) {
	// 构建请求
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/gateway/token-usage/agents", ca.baseURL), nil)
	if err != nil {
		return nil, err
	}

	// 添加认证头
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", ca.token))

	// 发送请求
	resp, err := ca.client.Do(req)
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
	var agentCosts []AgentCostInfo
	if err := json.Unmarshal(body, &agentCosts); err != nil {
		return nil, err
	}

	return agentCosts, nil
}
