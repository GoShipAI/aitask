# AI Task Management Backend

基于 AI 的任务管理系统后端服务

## 技术栈

- Go 1.21+
- Gin Web Framework
- GORM (ORM)
- MySQL
- Redis
- Zap (日志)
- Swagger (API 文档)
- JWT (认证)

## 计划结构

```
backend/
├── cmd/
│   └── server/          # 主程序入口
├── internal/
│   ├── config/          # 配置管理
│   ├── handler/         # HTTP 处理器
│   ├── service/         # 业务逻辑
│   ├── model/           # 数据模型
│   ├── repository/      # 数据访问层
│   └── middleware/      # 中间件
├── pkg/
│   ├── logger/          # 日志工具
│   ├── response/        # 响应格式
│   └── llm/             # LLM 客户端
├── docs/                # Swagger 文档
├── .env.example         # 环境变量示例
├── go.mod
└── Makefile
```

## 快速开始

### 1. 安装依赖

```bash
make deps
```

### 2. 配置环境变量

```bash
cp .env.example .env
# 编辑 .env 文件，填入你的配置
```

### 3. 运行服务

```bash
make run
```

### 4. 生成 API 文档

```bash
make swagger
```

访问 http://localhost:8080/swagger/index.html 查看 API 文档

## API 接口

### 认证

- `POST /api/auth/wechat/login` - 微信小程序登录

### Agent

- `GET /api/agents` - 获取 Agent 列表

### 计划

- `POST /api/plans` - 创建计划
- `GET /api/plans` - 获取计划列表
- `GET /api/plans/:id` - 获取计划详情
- `POST /api/plans/:id/complete` - 完成计划

### 任务

- `GET /api/tasks` - 获取任务列表
- `GET /api/tasks/:id` - 获取任务详情
- `PUT /api/tasks/:id/status` - 更新任务状态

## 开发

### 编译

```bash
make build
```

### 测试

```bash
make test
```

### 清理

```bash
make clean
```

## TODO

- [ ] 实现各个 LLM 提供商的客户端
- [ ] 完善任务生成逻辑
- [ ] 完善报告生成逻辑
- [ ] 添加单元测试
- [ ] 添加 API 限流
- [ ] 添加日志轮转
