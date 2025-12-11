#!/bin/bash

# 必须传入服务名，比如： ./build.sh user
if [ -z "$1" ]; then
    echo "Usage: $0 <service>"
    exit 1
fi

SERVICE=$1
SERVICE_PATH="$SERVICE"

# 自动识别服务目录，不需要手动维护
if [ ! -d "$SERVICE_PATH" ]; then
    echo "Unknown service: $SERVICE"
    exit 1
fi

API_PATH="$SERVICE_PATH/api"
RPC_PATH="$SERVICE_PATH/rpc"

# 检查 api / rpc 结构是否存在
if [ ! -d "$API_PATH" ] || [ ! -d "$RPC_PATH" ]; then
    echo "Service structure incomplete: $SERVICE (api/rpc missing)"
    exit 1
fi

# 构建 API
docker build \
    --build-arg SERVICE="$SERVICE/api" \
    --build-arg ENTRY="$SERVICE.go" \
    --build-arg ENTRY_NAME="$SERVICE-api" \
    -t "$SERVICE-api" .

# 构建 RPC
docker build \
    --build-arg SERVICE="$SERVICE/rpc" \
    --build-arg ENTRY="$SERVICE.go" \
    --build-arg ENTRY_NAME="$SERVICE-rpc" \
    -t "$SERVICE-rpc" .

# 启动 docker compose 两个服务
docker compose up -d --build "$SERVICE-api" "$SERVICE-rpc"

echo "Build and start finished for service: $SERVICE"