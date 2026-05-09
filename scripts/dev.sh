#!/bin/bash

# ============================================
# MoonRabbit 本地启动脚本
# ============================================
# 功能：使用 docker-compose 启动完整开发环境
# ============================================

set -e

cd "$(dirname "$0")/.."

echo "========================================"
echo "MoonRabbit 本地开发环境启动"
echo "========================================"

# 检查 Docker 是否运行
if ! docker info > /dev/null 2>&1; then
    echo "错误: Docker 未运行，请先启动 Docker Desktop"
    exit 1
fi

# 加载环境变量
if [ -f .env.local ]; then
    echo "加载环境变量配置..."
    export $(grep -v '^#' .env.local | xargs)
fi

# 构建并启动服务
echo ""
echo "启动服务..."
docker-compose up -d --build

# 等待服务启动
echo ""
echo "等待服务启动..."
sleep 10

# 显示服务状态
echo ""
echo "========================================"
echo "服务状态:"
echo "========================================"
docker-compose ps

echo ""
echo "========================================"
echo "访问地址:"
echo "  前端: http://localhost:5174"
echo "  后端: http://localhost:8080"
echo "  健康检查: http://localhost:8080/health"
echo "========================================"
echo ""
echo "查看日志: docker-compose logs -f"
echo "停止服务: docker-compose down"
echo ""