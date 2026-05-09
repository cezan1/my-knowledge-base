#!/bin/bash

# ============================================
# MoonRabbit 快速部署脚本
# ============================================
# 功能：
# 1. 本地构建前后端镜像
# 2. 打包上传到服务器
# 3. 服务器自动加载并重启服务
# ============================================

set -e

# 配置
SERVER_IP="${SERVER_IP:-}"
SERVER_USER="${SERVER_USER:-root}"
PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
BACKUP_FILE="moonrabbit_deploy.tar"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查服务器 IP
if [ -z "$SERVER_IP" ]; then
    echo "请设置服务器 IP 地址："
    echo "  export SERVER_IP=你的服务器IP"
    echo ""
    echo "或者直接运行："
    echo "  SERVER_IP=你的服务器IP ./scripts/deploy.sh"
    exit 1
fi

log_info "开始部署到服务器: $SERVER_IP"

# ============================================
# 步骤 1: 本地构建镜像
# ============================================
log_info "步骤 1: 构建前后端镜像..."

cd "$PROJECT_DIR"

log_info "构建前端镜像..."
docker-compose build frontend

log_info "构建后端镜像..."
docker-compose build api

# ============================================
# 步骤 2: 打包镜像
# ============================================
log_info "步骤 2: 打包镜像..."

# 停止运行中的容器（如果存在）
docker-compose down 2>/dev/null || true

# 保存所有需要的镜像
docker save \
    moonrabbit-frontend:latest \
    moonrabbit-api:latest \
    mysql:8.0.36 \
    typesense/typesense:0.25.2 \
    -o "$BACKUP_FILE"

log_info "镜像打包完成: $BACKUP_FILE"

# ============================================
# 步骤 3: 上传镜像到服务器
# ============================================
log_info "步骤 3: 上传镜像到服务器..."

log_warn "上传时间取决于网络状况，请耐心等待..."
scp "$BACKUP_FILE" "$SERVER_USER@$SERVER_IP:/opt/"

# ============================================
# 步骤 4: 服务器加载镜像并重启
# ============================================
log_info "步骤 4: 服务器加载镜像并重启服务..."

ssh "$SERVER_USER@$SERVER_IP" << 'EOF'
    set -e
    cd /opt

    # 加载镜像
    docker load -i moonrabbit_deploy.tar

    # 停止旧容器
    docker stop knowledge-base-frontend knowledge-base-api 2>/dev/null || true
    docker rm knowledge-base-frontend knowledge-base-api 2>/dev/null || true

    # 重启服务（使用环境变量）
    docker run -d \
        --name knowledge-base-frontend \
        --network kb-network \
        -p 5174:5173 \
        -e VITE_API_URL=http://${SERVER_IP}:8080 \
        moonrabbit-frontend:latest

    docker run -d \
        --name knowledge-base-api \
        --network kb-network \
        -p 8080:8080 \
        -e PORT=8080 \
        -e DB_HOST=knowledge-base-db \
        -e DB_PORT=3306 \
        -e DB_USER=root \
        -e DB_PASSWORD=password \
        -e DB_NAME=knowledge_base \
        -e JWT_SECRET=your_jwt_secret_key_here \
        -e TYPESENSE_HOST=knowledge-base-typesense \
        -e TYPESENSE_PORT=8108 \
        -e TYPESENSE_API_KEY=your_typesense_api_key_here \
        -e ALLOWED_ORIGINS=http://${SERVER_IP}:5174 \
        moonrabbit-api:latest

    # 清理tar文件
    rm -f moonrabbit_deploy.tar

    echo "部署完成！"
    echo "访问地址: http://${SERVER_IP}:5174"
EOF

# ============================================
# 完成
# ============================================
log_info "========================================"
log_info "部署完成！"
log_info "前端地址: http://$SERVER_IP:5174"
log_info "后端地址: http://$SERVER_IP:8080"
log_info "健康检查: http://$SERVER_IP:8080/health"
log_info "========================================"

# 清理本地 tar 文件
rm -f "$BACKUP_FILE"