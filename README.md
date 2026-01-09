# 磁盘性能评估工具 (Disk Benchmark)

一个用于评估磁盘 I/O 性能的 Web 工具，支持带宽测试、IOPS 测试、延迟测试、块大小探测和内存对比等多种测试类型。

## 功能特性

- **带宽测试** - 测量顺序读写带宽 (MB/s)
- **块大小探测** - 找出最优 I/O 块大小 (4KB ~ 16MB)
- **IOPS 测试** - 测量随机读写 IOPS
- **延迟测试** - 测量 I/O 延迟分布 (P50/P90/P99)
- **内存对比** - 对比磁盘与内存性能差异
- **完整测试** - 运行所有测试项目

## 技术栈

- **后端**: Go 1.21+ / Gin 框架
- **前端**: React 18 / TypeScript 5.x / Vite / TailwindCSS
- **通信**: REST API + WebSocket 实时进度

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18+
- npm 8+

### 一键部署

```bash
# 默认部署到 8088 端口
./deploy.sh deploy

# 指定端口部署
./deploy.sh -p 9000 deploy

# 通过环境变量指定端口
PORT=9000 ./deploy.sh deploy
```

### 访问服务

部署成功后，访问 http://localhost:8088 (或自定义端口)

## 部署脚本使用

```bash
用法: ./deploy.sh [选项] [命令]

命令:
  deploy    完整部署（编译+构建+启动）[默认]
  build     仅编译构建
  start     仅启动服务
  stop      停止服务
  restart   重启服务
  status    查看服务状态
  logs      查看日志
  help      显示帮助

选项:
  -p, --port <端口>    指定服务端口 (默认: 8088)
  -l, --log <文件>     指定日志文件 (默认: /tmp/disk-benchmark.log)
  -h, --help           显示帮助

示例:
  ./deploy.sh deploy -p 9000           # 部署到9000端口
  ./deploy.sh -p 8080 start            # 在8080端口启动服务
  ./deploy.sh stop                     # 停止服务
  ./deploy.sh status                   # 查看服务状态
```

## 手动构建

### 后端

```bash
cd backend
go build -o disk-benchmark ./cmd/server/main.go
./disk-benchmark -port 8088 -static ../frontend/dist -reports ../reports
```

### 前端

```bash
cd frontend
npm install
npm run build
```

## 项目结构

```
disk-benchmark/
├── backend/                 # Go 后端
│   ├── cmd/server/          # 入口
│   ├── internal/
│   │   ├── api/             # HTTP API
│   │   ├── benchmark/       # 测试逻辑
│   │   ├── models/          # 数据模型
│   │   ├── report/          # 报告生成
│   │   └── websocket/       # WebSocket
│   └── pkg/directio/        # Direct I/O 支持
├── frontend/                # React 前端
│   ├── src/
│   │   ├── components/      # 组件
│   │   ├── pages/           # 页面
│   │   ├── services/        # API 服务
│   │   └── types/           # 类型定义
│   └── dist/                # 构建输出
├── reports/                 # 测试报告
├── deploy.sh                # 部署脚本
└── README.md
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/system/info` | 获取系统信息 |
| GET | `/api/v1/disks` | 获取可用目录列表 |
| POST | `/api/v1/tasks` | 创建测试任务 |
| GET | `/api/v1/tasks` | 获取任务列表 |
| GET | `/api/v1/tasks/:id` | 获取任务详情 |
| POST | `/api/v1/tasks/:id/start` | 启动任务 |
| POST | `/api/v1/tasks/:id/cancel` | 取消任务 |
| DELETE | `/api/v1/tasks/:id` | 删除任务 |
| GET | `/ws` | WebSocket 实时进度 |

## 测试目录

默认支持以下测试目录：
- `/tmp` - 临时目录
- `/data/workspace` - 工作空间目录

## License

MIT
