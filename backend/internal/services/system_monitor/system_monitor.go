package system_monitor

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// SystemMonitor 系统监控服务
type SystemMonitor struct{}

// NewSystemMonitor 创建系统监控服务实例
func NewSystemMonitor() *SystemMonitor {
	return &SystemMonitor{}
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	CPU    CPUInfo    `json:"cpu"`
	Memory MemoryInfo `json:"memory"`
	Storage StorageInfo `json:"storage"`
}

// CPUInfo CPU 信息
type CPUInfo struct {
	Usage    float64 `json:"usage"`
	Cores    int     `json:"cores"`
	LoadAvg  float64 `json:"loadAvg"`
}

// MemoryInfo 内存信息
type MemoryInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	Usage     float64 `json:"usage"`
}

// StorageInfo 存储信息
type StorageInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	Usage     float64 `json:"usage"`
}

// GetSystemMetrics 获取系统指标
func (sm *SystemMonitor) GetSystemMetrics() (*SystemMetrics, error) {
	cpuInfo, err := sm.getCPUInfo()
	if err != nil {
		return nil, fmt.Errorf("获取 CPU 信息失败: %v", err)
	}

	memoryInfo, err := sm.getMemoryInfo()
	if err != nil {
		return nil, fmt.Errorf("获取内存信息失败: %v", err)
	}

	storageInfo, err := sm.getStorageInfo()
	if err != nil {
		return nil, fmt.Errorf("获取存储信息失败: %v", err)
	}

	return &SystemMetrics{
		CPU:    *cpuInfo,
		Memory: *memoryInfo,
		Storage: *storageInfo,
	}, nil
}

// getCPUInfo 获取 CPU 信息
func (sm *SystemMonitor) getCPUInfo() (*CPUInfo, error) {
	// 获取 CPU 使用率
	cmd := exec.Command("top", "-bn1")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")
	var usage float64
	var cores int

	for _, line := range lines {
		if strings.HasPrefix(line, "%Cpu(s):") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				usageStr := strings.TrimSuffix(parts[1], "%")
				usage, _ = strconv.ParseFloat(usageStr, 64)
			}
		} else if strings.Contains(line, "CPU(s):") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				coresStr := strings.TrimSuffix(parts[1], ",")
				cores, _ = strconv.Atoi(coresStr)
			}
		}
	}

	// 获取负载平均值
	cmd = exec.Command("uptime")
	output, err = cmd.Output()
	if err != nil {
		return nil, err
	}

	loadAvg := 0.0
	uptimeStr := string(output)
	if idx := strings.LastIndex(uptimeStr, ","); idx != -1 {
		loadStr := strings.TrimSpace(uptimeStr[idx+1:])
		loadAvg, _ = strconv.ParseFloat(loadStr, 64)
	}

	return &CPUInfo{
		Usage:    usage,
		Cores:    cores,
		LoadAvg:  loadAvg,
	}, nil
}

// getMemoryInfo 获取内存信息
func (sm *SystemMonitor) getMemoryInfo() (*MemoryInfo, error) {
	cmd := exec.Command("free", "-b")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")
	var total, used, free uint64

	for _, line := range lines {
		if strings.HasPrefix(line, "Mem:") {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				total, _ = strconv.ParseUint(parts[1], 10, 64)
				used, _ = strconv.ParseUint(parts[2], 10, 64)
				free, _ = strconv.ParseUint(parts[3], 10, 64)
			}
			break
		}
	}

	usage := 0.0
	if total > 0 {
		usage = float64(used) / float64(total) * 100
	}

	return &MemoryInfo{
		Total:     total,
		Used:      used,
		Free:      free,
		Usage:     usage,
	}, nil
}

// getStorageInfo 获取存储信息
func (sm *SystemMonitor) getStorageInfo() (*StorageInfo, error) {
	cmd := exec.Command("df", "-B1", "/")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")
	var total, used, free uint64

	for i, line := range lines {
		if i > 0 && line != "" {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				total, _ = strconv.ParseUint(parts[1], 10, 64)
				used, _ = strconv.ParseUint(parts[2], 10, 64)
				free, _ = strconv.ParseUint(parts[3], 10, 64)
			}
			break
		}
	}

	usage := 0.0
	if total > 0 {
		usage = float64(used) / float64(total) * 100
	}

	return &StorageInfo{
		Total:     total,
		Used:      used,
		Free:      free,
		Usage:     usage,
	}, nil
}
