# OpenClaw Monitor

A lightweight monitoring tool for OpenClaw that provides real-time system monitoring, gateway monitoring, and cost analysis capabilities without modifying any OpenClaw configuration or code.

## Features

### System Monitoring
- **CPU Monitoring**: Real-time CPU usage, core count, and load average
- **Memory Monitoring**: Memory usage, total, used, and free memory
- **Storage Monitoring**: Disk usage, total, used, and free storage

### Gateway Monitoring
- **Request Statistics**: Request count, success rate, and latency by agent
- **Full-Stack Audit**: Track requests, responses, routing decisions, and risk hits
- **Agent Management**: View status and performance of all agents

### Cost Analysis
- **Token Statistics**: Track token usage by agent
- **Cost Estimation**: Estimate costs based on token usage
- **Trend Analysis**: Analyze token usage and cost trends

### Deployment
- **Lightweight**: No dependency on Kubernetes or Docker
- **B/S Architecture**: Access via web browser
- **Public Access**: Access via public IP and port
- **Non-intrusive**: Does not modify any OpenClaw configuration or code

## Architecture

- **Backend**: Go 1.21+, Gin framework
- **Frontend**: React 19, ECharts for data visualization
- **Port**: 9002

## Project Structure

```
openclaw-monitor/
├── backend/                # Backend code
│   ├── cmd/server/         # Main entry point
│   ├── internal/           # Internal modules
│   └── go.mod              # Dependency management
├── frontend/               # Frontend code
│   ├── src/                # Source code
│   └── package.json        # Dependency management
├── config.yaml             # Configuration file
├── openclaw-token.json     # Token configuration
└── start.sh                # Start script
```

## Installation

### Prerequisites
- Go 1.21+
- Node.js 18+
- OpenClaw installed and running

### Steps

1. **Clone the repository**:
   ```bash
   git clone https://github.com/flashTianjiao/open-claw-monitor.git
   cd open-claw-monitor
   ```

2. **Configure OpenClaw token**:
   - Edit `openclaw-token.json` file
   - Replace `YOUR_OPENCLAW_GATEWAY_TOKEN` with your actual OpenClaw gateway token
   - You can get the token by running: `openclaw gateway token`

3. **Start the service**:
   ```bash
   ./start.sh
   ```

## Usage

### Access the monitoring interface
- Open your browser and navigate to: `http://<public-ip>:9002`

### Monitoring Features

1. **System Monitoring**:
   - View CPU, memory, and storage usage
   - Monitor system performance in real-time

2. **Gateway Monitoring**:
   - View request statistics by agent
   - Track routing decisions and risk hits
   - Monitor agent status and performance

3. **Cost Analysis**:
   - View token usage statistics
   - Estimate costs based on token usage
   - Analyze cost trends

## Configuration

### config.yaml
```yaml
server:
  port: 9002  # Port for the monitoring service

openclaw:
  baseUrl: http://localhost:18789  # OpenClaw gateway URL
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

## Troubleshooting

### Common Issues

1. **Token not set**:
   - Ensure you have set the correct OpenClaw gateway token in `openclaw-token.json`

2. **Service not starting**:
   - Check if Go and Node.js are installed correctly
   - Ensure OpenClaw is running
   - Check the logs for any error messages

3. **Cannot access the interface**:
   - Ensure port 9002 is open in your firewall
   - Check if the service is running: `ps aux | grep openclaw-monitor`

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the LICENSE file for details.
