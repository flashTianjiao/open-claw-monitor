#!/bin/bash

# 检查配置文件
if [ ! -f "config.yaml" ]; then
    echo "错误: 未找到 config.yaml 文件"
    echo "正在创建默认配置文件..."
    cat > config.yaml << EOF
server:
  port: 9002

openclaw:
  baseUrl: http://localhost:18789
EOF
    echo "默认配置文件已创建"
fi

# 检查令牌文件
if [ ! -f "openclaw-token.json" ]; then
    echo "错误: 未找到 openclaw-token.json 文件"
    echo "正在创建默认令牌文件..."
    cat > openclaw-token.json << EOF
{
  "gateway": {
    "baseUrl": "http://localhost:18789",
    "token": "YOUR_OPENCLAW_GATEWAY_TOKEN"
  }
}
EOF
    echo "默认令牌文件已创建，请修改为真实的 OpenClaw 网关令牌"
    exit 1
fi

# 检查后端依赖
if [ ! -f "backend/go.sum" ]; then
    echo "正在下载后端依赖..."
    cd backend && go mod tidy && cd ..
    if [ $? -ne 0 ]; then
        echo "错误: 下载后端依赖失败"
        exit 1
    fi
fi

# 构建后端
if [ ! -f "bin/backend" ]; then
    echo "正在构建后端..."
    mkdir -p bin
    cd backend && go build -o ../bin/backend ./cmd/server && cd ..
    if [ $? -ne 0 ]; then
        echo "错误: 构建后端失败"
        exit 1
    fi
fi

# 检查前端目录
if [ ! -d "frontend/dist" ]; then
    echo "警告: 前端构建目录不存在"
    echo "正在创建默认前端目录..."
    mkdir -p frontend/dist
    cat > frontend/dist/index.html << EOF
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>OpenClaw Monitor</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            margin: 0;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 800px;
            margin: 0 auto;
            background-color: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
        }
        p {
            color: #666;
        }
        .status {
            padding: 10px;
            margin: 10px 0;
            border-radius: 4px;
        }
        .status.success {
            background-color: #d4edda;
            color: #155724;
            border: 1px solid #c3e6cb;
        }
        .status.error {
            background-color: #f8d7da;
            color: #721c24;
            border: 1px solid #f5c6cb;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>OpenClaw Monitor</h1>
        <p>OpenClaw 监控工具服务已启动</p>
        <div class="status success">
            <strong>服务状态:</strong> 运行中
        </div>
        <div class="status success">
            <strong>API 地址:</strong> http://localhost:9002/api/v1
        </div>
        <div class="status error">
            <strong>前端未构建:</strong> 请构建前端代码或使用默认前端
        </div>
    </div>
</body>
</html>
EOF
    echo "默认前端已创建"
fi

# 启动服务
echo "正在启动 OpenClaw 监控服务..."
./bin/backend --config=config.yaml --token=openclaw-token.json
