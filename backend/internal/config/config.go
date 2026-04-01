package config

import (
	"encoding/json"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	OpenClaw OpenClawConfig `yaml:"openclaw"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// OpenClawConfig OpenClaw 配置
type OpenClawConfig struct {
	BaseURL string `yaml:"baseUrl"`
}

// LoadConfig 从文件加载配置
func LoadConfig(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {

		return nil, err
	}

	// 设置默认值
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}

	if config.OpenClaw.BaseURL == "" {
		config.OpenClaw.BaseURL = "http://localhost:18789"
	}

	return &config, nil
}

// LoadTokenFromFile 从文件加载令牌
func LoadTokenFromFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	var tokenConfig struct {
		Gateway struct {
			BaseURL string `json:"baseUrl"`
			Token   string `json:"token"`
		} `json:"gateway"`
	}

	if err := json.Unmarshal(data, &tokenConfig); err != nil {
		return "", err
	}

	return tokenConfig.Gateway.Token, nil
}
