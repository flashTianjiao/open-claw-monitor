# OpenClaw 监控工具

一个轻量级的 OpenClaw 监控工具，提供实时系统监控、Gateway 监控和成本分析功能，无需修改任何 OpenClaw 配置或代码。

## 功能特性

### 系统监控
- **CPU 监控**：实时监控 CPU 使用率、核心数和负载平均值
- **内存监控**：监控内存使用情况、总量、已用和可用内存
- **存储监控**：监控磁盘使用情况、总量、已用和可用存储

### Gateway 监控
- **请求统计**：按 Agent 统计请求数量、成功率和响应时间
- **全链路审计**：追踪请求、响应、路由决策和风险命中
- **Agent 管理**：查看所有 Agent 的状态和性能

### 成本分析
- **Token 统计**：按 Agent 统计 Token 使用情况
- **成本估算**：基于 Token 使用量估算成本
- **趋势分析**：分析 Token 使用和成本趋势

### 部署特性
- **轻量级**：不依赖 Kubernetes 或 Docker
- **B/S 架构**：通过 Web 浏览器访问
- **公网访问**：通过公网 IP 和端口访问
- **非侵入式**：不修改任何 OpenClaw 配置或代码

## 技术架构

- **后端**：Go 1.21+、Gin 框架
- **前端**：React 19、ECharts 数据可视化
- **端口**：9002

## 项目结构

```
openclaw-monitor/
├── backend/                # 后端代码
│   ├── cmd/server/         # 主入口
│   ├── internal/           # 内部模块
│   └── go.mod              # 依赖管理
├── frontend/               # 前端代码
│   ├── src/                # 源代码
│   └── package.json        # 依赖管理
├── config.yaml             # 配置文件
├── openclaw-token.json     # 令牌配置
└── start.sh                # 启动脚本
```

## 安装说明

### 前置条件
- Go 1.21+
- Node.js 18+
- OpenClaw 已安装并运行

### 安装步骤

1. **克隆仓库**：
   ```bash
   git clone https://github.com/flashTianjiao/open-claw-monitor.git
   cd open-claw-monitor
   ```

2. **配置 OpenClaw 令牌**：
   - 编辑 `openclaw-token.json` 文件
   - 将 `YOUR_OPENCLAW_GATEWAY_TOKEN` 替换为实际的 OpenClaw 网关令牌
   - 您可以通过运行以下命令获取令牌：`openclaw gateway token`

3. **启动服务**：
   ```bash
   ./start.sh
   ```

## 使用方法

### 访问监控界面
- 打开浏览器并导航至：`http://<公网IP>:9002`

### 监控功能

1. **系统监控**：
   - 查看 CPU、内存和存储使用情况
   - 实时监控系统性能

2. **Gateway 监控**：
   - 按 Agent 查看请求统计
   - 追踪路由决策和风险命中
   - 监控 Agent 状态和性能

3. **成本分析**：
   - 查看 Token 使用统计
   - 基于 Token 使用量估算成本
   - 分析成本趋势

## 配置说明

### config.yaml
```yaml
server:
  port: 9002  # 监控服务端口

openclaw:
  baseUrl: http://localhost:18789  # OpenClaw 网关 URL
```

### openclaw-token.json
```json
{
  "gateway": {
    "baseUrl": "http://localhost:18789",
    "token": "YOUR_OPENCLAW_GATEWAY_TOKEN"
  }
}
```

## 故障排除

### 常见问题

1. **令牌未设置**：
   - 确保您已在 `openclaw-token.json` 中设置了正确的 OpenClaw 网关令牌

2. **服务无法启动**：
   - 检查 Go 和 Node.js 是否已正确安装
   - 确保 OpenClaw 正在运行
   - 检查日志中的错误消息

3. **无法访问界面**：
   - 确保防火墙已开放 9002 端口
   - 检查服务是否正在运行：`ps aux | grep openclaw-monitor`

## 贡献

欢迎贡献！请随时提交 Pull Request。

## 许可证

本项目采用 MIT 许可证 - 详见 LICENSE 文件。
