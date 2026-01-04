# AI 任务管理系统 - 快速启动指南

## 环境要求

- Go 1.21+
- MySQL 8.0+
- Redis
- Node.js 16+

## 后端启动步骤

### 1. 安装依赖

```bash
cd backend
go mod download
```

### 2. 配置环境变量

复制环境变量模板并配置:

```bash
cp .env.example .env
```

编辑 `.env` 文件,配置以下必要项:

```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=aitask

# Redis 配置
REDIS_HOST=localhost
REDIS_PORT=6379

# JWT 密钥 (生产环境请修改)
JWT_SECRET=your-secret-key-change-in-production

# 阿里百炼配置 (可选,如不配置将使用Mock数据)
BAILIAN_API_KEY=your_bailian_api_key
BAILIAN_APP_ID=your_bailian_app_id
```

### 3. 创建数据库

运行数据库初始化程序:

```bash
go run cmd/initdb/main.go
```

### 4. 启动服务

```bash
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动。

首次启动时会自动:
- 创建所有数据表
- 初始化5个预设 AI Agent (学习助手、计划管理助手、健身教练、写作助手、生活规划师)

## 前端启动步骤

### 1. 安装依赖

```bash
cd frontend
npm install
```

### 2. 配置环境

查看 `.env.development` 文件,确保 API 地址正确:

```bash
VITE_API_BASE_URL=http://localhost:8080/api
```

### 3. 启动开发服务器

```bash
# 微信小程序开发
npm run dev:mp-weixin

# H5 开发
npm run dev:h5

# 或者使用默认的 dev 命令
npm run dev
```

## API 测试

### 获取 Agent 列表

```bash
curl http://localhost:8080/api/agents
```

### 创建计划(需要先登录获取 token)

```bash
curl -X POST http://localhost:8080/api/plans \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agentId": 1,
    "description": "我想学习 Go 语言,帮我制定一个月的学习计划"
  }'
```

## LLM 配置说明

系统支持以下 LLM 提供商:

### 1. 阿里百炼 (已实现)

需要配置:
- `BAILIAN_API_KEY`: 百炼 API Key
- `BAILIAN_APP_ID`: 百炼应用 ID

如何获取:
1. 访问[阿里云百炼平台](https://bailian.console.aliyun.com/)
2. 创建应用
3. 获取 API Key 和 App ID

### 2. 其他 LLM (使用 Mock)

- OpenAI
- Google Gemini
- 豆包

这些提供商当前使用 Mock 客户端生成示例数据。如需接入真实 API,可参考 `pkg/llm/bailian_client.go` 实现。

## Mock vs 真实 LLM

- **未配置 LLM API Key**: 系统自动使用 Mock 客户端,生成预设的示例任务和报告
- **已配置 LLM API Key**: 系统使用真实的 LLM API 生成个性化的任务和报告

Mock 客户端仍然会返回结构化的数据,可用于开发和测试,不会影响系统功能。

## 常见问题

### 1. 数据库连接失败

确保 MySQL 已启动,并且 `.env` 中的数据库配置正确。

### 2. Redis 连接失败

确保 Redis 已启动,如果不需要 Redis,可以暂时注释掉 main.go 中的 Redis 初始化代码。

### 3. 微信登录失败

需要配置微信小程序的 AppID 和 Secret。如果只是开发测试,可以跳过登录直接测试其他 API。

## 计划架构

```
backend/
├── cmd/
│   ├── server/      # 主服务入口
│   └── initdb/      # 数据库初始化工具
├── internal/
│   ├── config/      # 配置管理
│   ├── dto/         # 请求/响应数据结构
│   ├── handler/     # HTTP 处理器
│   ├── middleware/  # 中间件
│   ├── model/       # 数据模型
│   ├── repository/  # 数据访问层
│   └── service/     # 业务逻辑层
├── pkg/
│   ├── llm/         # LLM 客户端
│   ├── logger/      # 日志工具
│   └── response/    # 统一响应格式
└── .env             # 环境变量配置

frontend/
├── src/
│   ├── api/         # API 请求封装
│   ├── hooks/       # 组合式函数
│   ├── pages/       # 页面组件
│   ├── stores/      # 状态管理
│   ├── types/       # 类型定义
│   └── utils/       # 工具函数
└── .env.development # 开发环境配置
```

## 下一步

1. 配置真实的 LLM API Key 体验 AI 生成功能
2. 配置微信小程序实现用户登录
3. 根据需求定制 AI Agent 的 Prompt
4. 扩展更多 LLM 提供商支持
