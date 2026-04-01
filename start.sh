#!/bin/bash

# 检查令牌文件
if [ ! -f "openclaw-token.json" ]; then
    echo "错误: 未找到 openclaw-token.json 文件"
    echo "请创建该文件并填入 OpenClaw 网关令牌"
    exit 1
fi

# 暂时跳过令牌检查
# TOKEN=$(grep -oP '"token": "\K[^"]+' openclaw-token.json)
# if [ "$TOKEN" == "YOUR_OPENCLAW_GATEWAY_TOKEN" ]; then
#     echo "错误: 请在 openclaw-token.json 文件中设置真实的 OpenClaw 网关令牌"
#     exit 1
# fi

echo "正在构建后端服务..."
cd backend

go build -o ../bin/openclaw-monitor cmd/server/main.go
if [ $? -ne 0 ]; then
    echo "构建后端服务失败"
    exit 1
fi

cd ..
echo "后端服务构建成功"

echo "正在构建前端..."
cd frontend

npm install
if [ $? -ne 0 ]; then
    echo "安装前端依赖失败"
    exit 1
fi

npm run build
if [ $? -ne 0 ]; then
    echo "构建前端失败"
    exit 1
fi

cd ..
echo "前端构建成功"

echo "正在启动监控服务..."
./bin/openclaw-monitor --config=config.yaml --token=openclaw-token.json
