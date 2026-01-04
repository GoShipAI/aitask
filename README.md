# AI 任务管理系统

基于 AI 的智能任务管理系统，通过大模型自动生成和规划任务。

## 项目简介

AI 任务管理系统是一个前后端一体化的智能任务规划工具：

1. **AI Agent 驱动** - 系统预设多个 AI Agent，不同 Agent 具备不同能力，支持 OpenAI、Gemini、阿里百炼、豆包等多种大模型
2. **智能任务生成** - 根据用户需求和选择的 Agent，自动创建多个任务并按天规划
3. **计划管理** - 一次沟通产生一个计划，包含多个任务，支持查看、跟踪和完成
4. **智能报告** - 任务完成后，AI 自动分析完成情况并生成报告
5. **微信登录** - 支持小程序和 H5 微信授权登录

## 项目结构

```
aitask/
├── backend/              # 后端服务 (Go)
│   ├── cmd/              # 程序入口
│   ├── internal/         # 内部代码
│   ├── pkg/              # 公共包
│   ├── docs/             # Swagger 文档
│   ├── config.dev.yaml   # 开发环境配置
│   ├── config.prod.yaml  # 生产环境配置
│   └── Makefile          # 构建脚本
├── frontend/             # 前端应用 (Uni-app)
│   ├── src/              # 源代码
│   ├── dist/             # 构建产物
│   ├── .env.development  # 开发环境变量
│   └── .env.production   # 生产环境变量
└── README.md
```

## 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM (自动建表)
- **数据库**: MySQL 5.7+
- **缓存**: Redis
- **日志**: Zap
- **文档**: Swagger
- **认证**: JWT

### 前端
- **框架**: Uni-app (Vue3 + Composition API)
- **状态管理**: Pinia
- **语言**: TypeScript
- **构建工具**: Vite
- **Node.js**: 18.x (推荐)

---

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 18.x
- MySQL 5.7+
- Redis 6.0+
- 微信开发者工具（小程序开发）

### 1. 克隆项目

```bash
git clone <repository-url>
cd aitask
```

### 2. 数据库初始化

```bash
# 登录 MySQL
mysql -u root -p

# 创建数据库
CREATE DATABASE IF NOT EXISTS aitask DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

> 注意：表结构由 GORM 自动创建，首次启动服务时会自动迁移

### 3. 后端启动

```bash
cd backend

# 复制并修改配置文件
cp config.dev.yaml config.yaml

# 编辑配置文件，填入以下信息：
# - 数据库连接信息
# - Redis 连接信息
# - 微信小程序 AppID 和 Secret
# - LLM API Key（至少配置一个）

# 安装依赖
make deps

# 运行服务（开发模式）
make run
```

后端服务默认在 `http://localhost:10000` 启动

### 4. 前端启动

```bash
cd frontend

# 安装依赖
npm install

# 微信小程序开发模式
npm run dev:mp-weixin

# 或 H5 开发模式
npm run dev:h5
```

### 5. 微信小程序调试

1. 打开微信开发者工具
2. 导入项目，选择 `frontend/dist/dev/mp-weixin` 目录
3. 填入你的小程序 AppID

---

## 配置说明

### 后端配置 (config.yaml)

```yaml
server:
  port: 10000                    # 服务端口

database:
  host: localhost
  port: 3306
  user: root
  password: "your-password"      # 数据库密码
  name: aitask

redis:
  host: localhost
  port: 6379
  password: ""                   # Redis 密码（如有）
  db: 0

jwt:
  secret: your-jwt-secret-key    # JWT 密钥（生产环境请修改）
  expire_hours: 7200             # Token 过期时间（小时）

wechat:
  # 小程序配置
  appid: your-miniprogram-appid
  secret: your-miniprogram-secret
  # 公众号配置（H5 微信授权登录）
  mp_appid: your-mp-appid
  mp_secret: your-mp-secret

llm:
  openai:
    api_key: "sk-xxx"
    base_url: https://api.openai.com/v1
  gemini:
    api_key: "your-gemini-key"
  bailian:
    api_key: "your-bailian-key"
  doubao:
    api_key: "your-doubao-key"
```

### 前端环境变量

**开发环境** (.env.development):
```
VITE_API_BASE_URL=http://127.0.0.1:10000/api
VITE_MP_APPID=your-mp-appid
```

**生产环境** (.env.production):
```
VITE_API_BASE_URL=https://your-domain.com/api
VITE_MP_APPID=your-mp-appid
```

---

## 生产部署

### 后端部署

```bash
cd backend

# 编译生产版本
make build

# 生成的二进制文件在 bin/aitask-backend

# 使用部署脚本启动（需要先配置 config.prod.yaml）
chmod +x deploy.sh

# 启动服务
./deploy.sh start prod

# 停止服务
./deploy.sh stop

# 重启服务
./deploy.sh restart prod

# 查看状态
./deploy.sh status
```

### 前端部署

```bash
cd frontend

# 构建微信小程序生产版本
npm run build:mp-weixin
# 产物目录: dist/build/mp-weixin

# 构建 H5 生产版本
npm run build:h5
# 产物目录: dist/build/h5

# 构建所有平台
npm run build:all
```

**微信小程序发布:**
1. 使用微信开发者工具打开 `dist/build/mp-weixin`
2. 点击"上传"提交审核

**H5 部署:**
1. 将 `dist/build/h5` 目录内容部署到 Web 服务器
2. 配置 Nginx 反向代理 API 请求到后端

### Nginx 配置示例

```nginx
server {
    listen 80;
    server_name your-domain.com;

    # H5 前端
    location / {
        root /var/www/aitask/h5;
        try_files $uri $uri/ /index.html;
    }

    # API 代理
    location /api {
        proxy_pass http://127.0.0.1:10000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

---

## API 接口

### 认证
- `POST /api/auth/wechat/login` - 微信登录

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

详细 API 文档请访问: `http://localhost:10000/swagger/index.html`

---

## 开发指南

### 后端开发

```bash
cd backend

# 生成 Swagger 文档
make swagger

# 运行测试
make test

# 清理构建产物
make clean
```

### 前端开发

```bash
cd frontend

# 类型检查
npm run type-check

# 支持的平台
npm run dev:mp-weixin      # 微信小程序
npm run dev:mp-alipay      # 支付宝小程序
npm run dev:mp-baidu       # 百度小程序
npm run dev:h5             # H5 网页
```

### 目录规范

前端代码结构：
```
src/
├── api/           # 接口请求封装
├── hooks/         # 逻辑复用
├── stores/        # Pinia 状态管理
├── components/    # 通用/业务组件
├── pages/         # 主包页面（仅 tabBar 页面）
├── subpackages/   # 分包页面
├── utils/         # 工具函数
└── types/         # 全局类型定义
```

---

## 常见问题

### Q: 后端启动报数据库连接错误
A: 检查 MySQL 服务是否启动，以及 config.yaml 中的数据库配置是否正确

### Q: 微信小程序登录失败
A: 确认已在微信公众平台配置正确的服务器域名，并在 config.yaml 中填入正确的 AppID 和 Secret

### Q: 前端编译报错 Node 版本问题
A: 推荐使用 Node.js 18.x，可通过 nvm 切换版本：
```bash
nvm use 18
```

### Q: LLM 调用失败
A: 检查对应模型的 API Key 是否正确配置，以及网络是否能访问对应的 API 服务

---

## License

MIT
