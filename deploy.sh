#!/bin/bash
#
# 磁盘基准测试工具 - 一键部署脚本
#

set -e

# 配置
PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
PORT="${PORT:-8088}"
LOG_FILE="${LOG_FILE:-/tmp/disk-benchmark.log}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 解析命令行参数
parse_args() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -p|--port)
                PORT="$2"
                shift 2
                ;;
            -l|--log)
                LOG_FILE="$2"
                shift 2
                ;;
            -h|--help|help)
                show_help
                exit 0
                ;;
            -*)
                log_error "未知选项: $1"
                show_help
                exit 1
                ;;
            *)
                COMMAND="$1"
                shift
                ;;
        esac
    done
}

# 检查环境
check_environment() {
    log_info "检查环境..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go 未安装，请先安装 Go 1.21+"
        exit 1
    fi
    
    if ! command -v node &> /dev/null; then
        log_error "Node.js 未安装，请先安装 Node.js 18+"
        exit 1
    fi
    
    if ! command -v npm &> /dev/null; then
        log_error "npm 未安装"
        exit 1
    fi
    
    log_info "Go 版本: $(go version | awk '{print $3}')"
    log_info "Node 版本: $(node -v)"
    log_info "npm 版本: $(npm -v)"
}

# 编译后端
build_backend() {
    log_info "编译后端..."
    cd "$PROJECT_DIR/backend"
    go build -o disk-benchmark ./cmd/server/main.go
    log_info "后端编译完成"
}

# 构建前端
build_frontend() {
    log_info "构建前端..."
    cd "$PROJECT_DIR/frontend"
    
    # 检查是否需要安装依赖
    if [ ! -d "node_modules" ]; then
        log_info "安装前端依赖..."
        npm install
    fi
    
    npm run build
    log_info "前端构建完成"
}

# 停止旧服务
stop_service() {
    log_info "停止旧服务..."
    pkill -f "disk-benchmark.*-port" 2>/dev/null || true
    sleep 1
}

# 启动服务
start_service() {
    log_info "启动服务..."
    cd "$PROJECT_DIR/backend"
    
    # 确保 reports 目录存在
    mkdir -p "$PROJECT_DIR/reports"
    
    # 启动服务
    nohup ./disk-benchmark \
        -port "$PORT" \
        -static "$PROJECT_DIR/frontend/dist" \
        -reports "$PROJECT_DIR/reports" \
        > "$LOG_FILE" 2>&1 &
    
    sleep 2
    
    # 验证服务是否启动
    if curl -s "http://localhost:$PORT/api/v1/system/info" > /dev/null 2>&1; then
        log_info "服务启动成功!"
        log_info "访问地址: http://localhost:$PORT"
        log_info "日志文件: $LOG_FILE"
    else
        log_error "服务启动失败，请检查日志: $LOG_FILE"
        exit 1
    fi
}

# 显示帮助
show_help() {
    echo "用法: $0 [选项] [命令]"
    echo ""
    echo "命令:"
    echo "  deploy    完整部署（编译+构建+启动）[默认]"
    echo "  build     仅编译构建"
    echo "  start     仅启动服务"
    echo "  stop      停止服务"
    echo "  restart   重启服务"
    echo "  status    查看服务状态"
    echo "  logs      查看日志"
    echo "  help      显示帮助"
    echo ""
    echo "选项:"
    echo "  -p, --port <端口>    指定服务端口 (默认: 8088)"
    echo "  -l, --log <文件>     指定日志文件 (默认: /tmp/disk-benchmark.log)"
    echo "  -h, --help           显示帮助"
    echo ""
    echo "示例:"
    echo "  $0 deploy -p 9000           # 部署到9000端口"
    echo "  $0 -p 8080 start            # 在8080端口启动服务"
    echo "  PORT=9000 $0 deploy         # 通过环境变量指定端口"
}

# 查看状态
show_status() {
    if pgrep -f "disk-benchmark.*-port" > /dev/null; then
        log_info "服务运行中"
        pgrep -af "disk-benchmark.*-port"
    else
        log_warn "服务未运行"
    fi
}

# 查看日志
show_logs() {
    if [ -f "$LOG_FILE" ]; then
        tail -f "$LOG_FILE"
    else
        log_warn "日志文件不存在: $LOG_FILE"
    fi
}

# 主逻辑
COMMAND=""
parse_args "$@"

case "${COMMAND:-deploy}" in
    deploy)
        check_environment
        build_backend
        build_frontend
        stop_service
        start_service
        ;;
    build)
        check_environment
        build_backend
        build_frontend
        ;;
    start)
        stop_service
        start_service
        ;;
    stop)
        stop_service
        log_info "服务已停止"
        ;;
    restart)
        stop_service
        start_service
        ;;
    status)
        show_status
        ;;
    logs)
        show_logs
        ;;
    *)
        log_error "未知命令: $COMMAND"
        show_help
        exit 1
        ;;
esac
