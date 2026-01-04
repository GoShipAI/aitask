# AI Task Management Frontend

基于 Uni-app 的 AI 任务管理系统前端

## 技术栈

- Uni-app 3.x
- Vue 3 + Composition API
- TypeScript
- Pinia (状态管理)
- uView Plus (UI 组件库)
- Vite (构建工具)

## 计划结构

```
frontend/
├── src/
│   ├── api/              # API 接口封装
│   │   ├── auth.ts
│   │   ├── agent.ts
│   │   ├── plan.ts
│   │   └── task.ts
│   ├── hooks/            # 逻辑复用
│   │   └── useAuth.ts
│   ├── stores/           # Pinia 状态管理
│   │   └── userStore.ts
│   ├── components/       # 通用/业务组件
│   ├── pages/            # 页面
│   │   ├── index/        # 首页
│   │   ├── tasks/        # 任务列表
│   │   ├── create/       # 创建任务
│   │   ├── plans/     # 计划列表
│   │   └── profile/      # 个人中心
│   ├── utils/            # 工具函数
│   │   ├── request.ts    # 请求封装
│   │   └── auth.ts       # 认证工具
│   ├── types/            # 类型定义
│   │   └── index.ts
│   ├── static/           # 静态资源
│   ├── App.vue
│   ├── main.ts
│   ├── pages.json        # 页面配置
│   └── manifest.json     # 应用配置
├── .env.development      # 开发环境变量
├── .env.production       # 生产环境变量
├── package.json
├── tsconfig.json
├── vite.config.ts
└── README.md
```

## 快速开始

### 1. 安装依赖

```bash
npm install
# 或
yarn install
# 或
pnpm install
```

### 2. 配置环境变量

编辑 `.env.development` 和 `.env.production` 文件，配置 API 地址

### 3. 运行计划

#### 微信小程序

```bash
npm run dev:mp-weixin
```

然后使用微信开发者工具打开 `dist/dev/mp-weixin` 目录

#### H5

```bash
npm run dev:h5
```

访问 http://localhost:3000

#### App

```bash
npm run dev:app
```

### 4. 构建计划

#### 微信小程序

```bash
npm run build:mp-weixin
```

#### H5

```bash
npm run build:h5
```

#### App

```bash
npm run build:app
```

## 功能模块

### 1. 首页

- 展示产品介绍
- 微信登录入口
- 快速开始

### 2. 任务列表

- 按日期查看任务
- 任务状态管理
- 快速完成任务

### 3. 创建任务

- 选择 AI Agent
- 输入需求描述
- AI 生成任务计划

### 4. 计划列表

- 查看所有计划
- 计划状态展示
- 计划详情

### 5. 个人中心

- 用户信息展示
- 计划管理
- 退出登录

## 开发规范

### 代码风格

- 使用 TypeScript
- 遵循 Vue 3 Composition API 规范
- 组件采用 `<script setup>` 语法
- 样式使用 rpx 单位

### 文件命名

- 组件文件：PascalCase (如 `UserCard.vue`)
- 工具文件：camelCase (如 `request.ts`)
- 页面文件：小写 + 连字符 (如 `index.vue`)

### API 调用

所有 API 请求必须通过 `src/api` 目录中的封装函数调用，不要在组件中直接使用 `uni.request`

### 状态管理

全局状态使用 Pinia 管理，存放在 `src/stores` 目录

### 类型定义

所有接口返回的数据类型定义在 `src/types/index.ts`

## 注意事项

1. 开发微信小程序时，需要在微信公众平台配置服务器域名
2. 使用条件编译处理平台差异
3. 图片等静态资源放在 `static` 目录
4. 使用 uView Plus 组件时查阅官方文档

## TODO

- [ ] 添加任务详情页
- [ ] 添加计划详情页
- [ ] 完善错误处理
- [ ] 添加加载状态优化
- [ ] 添加骨架屏
- [ ] 优化用户体验
