# Mock 模式使用说明

## 概述

计划已配置 Mock 模式，可以在没有后端 API 的情况下进行前端开发和测试。

## 切换 Mock 模式

### 启用 Mock 模式（当前状态）

编辑 `src/config/mock.ts` 文件：

```typescript
export const USE_MOCK = true  // 使用 Mock 数据
```

### 切换到真实 API

编辑 `src/config/mock.ts` 文件：

```typescript
export const USE_MOCK = false  // 使用真实 API
```

**就是这么简单！** 只需要修改这一个配置文件，整个应用就会自动切换到真实 API。

## Mock 数据配置

所有 Mock 数据都在 `src/config/mock.ts` 文件中定义：

### 1. 智能体数据（MOCK_AGENTS）

包含 6 个预设智能体：
- 运动教练
- 学习助手
- 时间管理
- 健康顾问
- 写作助手
- 理财规划

### 2. 延迟配置（MOCK_DELAY）

模拟真实 API 的响应时间：
- `SHORT`: 300ms - 列表加载
- `MEDIUM`: 800ms - 创建、更新操作
- `LONG`: 1500ms - 复杂操作

### 3. 其他 Mock 数据

- `MOCK_USER`: 模拟用户数据
- `MOCK_PlanS`: 模拟计划数据
- `MOCK_TASKS`: 模拟任务数据

## 已实现 Mock 的 API

### Agent API (`src/api/agent.ts`)
- ✅ `getAgentList()` - 获取智能体列表

### Plan API (`src/api/plan.ts`)
- ✅ `createPlan()` - 创建计划
- ✅ `getPlanList()` - 获取计划列表
- ✅ `getPlan()` - 获取单个计划
- ✅ `completePlan()` - 完成计划

### Task API (`src/api/task.ts`)
- ✅ `getTaskList()` - 获取任务列表
- ✅ `getTask()` - 获取单个任务
- ✅ `updateTaskStatus()` - 更新任务状态

## 测试流程

### 使用 Mock 模式测试完整流程

1. **启动计划**
   ```bash
   npm run dev:h5
   # 或
   npm run dev:mp-weixin
   ```

2. **测试智能体选择**
   - 点击底部 TabBar 的"创建"按钮
   - 应该看到 6 个智能体卡片
   - 每个卡片显示：头像、名称、描述、模型、使用次数

3. **测试任务创建**
   - 点击任意智能体
   - 输入任务描述（例如："每天跑步30分钟"）
   - 点击"开始生成"按钮
   - 等待 0.8 秒（模拟 API 延迟）
   - 应该弹出成功提示框

4. **测试成功弹框**
   - 查看绿色成功图标动画
   - 查看提示文案
   - 测试"稍后查看"按钮（返回上一页）
   - 测试"立即查看"按钮（跳转到任务列表）

## 接入真实 API 的步骤

### 第一步：确认后端 API 已启动

确保后端服务运行在 `http://localhost:8080`（或修改 `.env` 文件中的 `VITE_API_BASE_URL`）

### 第二步：关闭 Mock 模式

编辑 `src/config/mock.ts`：

```typescript
export const USE_MOCK = false
```

### 第三步：确保已登录

真实 API 需要认证，确保：
1. 用户已登录（有有效的 token）
2. token 存储在 localStorage 中（key: 'token'）

### 第四步：测试

刷新页面，所有 API 请求将发送到真实后端。

## API 接口规范

确保后端 API 遵循以下规范：

### 响应格式

```typescript
{
  code: 0,           // 0 表示成功
  msg: "success",    // 消息
  data: {}          // 数据
}
```

### 认证

所有请求需要在 Header 中携带 token：

```
Authorization: Bearer <token>
```

### Agent 接口

**GET /api/agents**

响应：
```json
{
  "code": 0,
  "data": [
    {
      "id": 1,
      "name": "运动教练",
      "description": "专业的运动习惯养成助手",
      "model": "gpt-4",
      "modelName": "GPT-4",
      "isActive": true,
      "usageCount": 128,
      "createdAt": "2024-01-01T00:00:00Z",
      "updatedAt": "2024-01-01T00:00:00Z"
    }
  ]
}
```

### Plan 接口

**POST /api/plans**

请求：
```json
{
  "agentId": 1,
  "description": "每天运动30分钟"
}
```

响应：
```json
{
  "code": 0,
  "data": {
    "id": 1,
    "userId": 1,
    "agentId": 1,
    "description": "每天运动30分钟",
    "status": "active",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  }
}
```

## 常见问题

### Q: Mock 数据会保存吗？

A: 不会。Mock 数据存在内存中，刷新页面后会重置。

### Q: 如何添加更多 Mock 数据？

A: 编辑 `src/config/mock.ts`，在相应的数组中添加新数据。

### Q: 如何修改 Mock 延迟时间？

A: 编辑 `src/config/mock.ts` 中的 `MOCK_DELAY` 配置。

### Q: TypeScript 报错怎么办？

A: 这些是 IDE 的类型检查错误，不影响实际运行。可以忽略或配置 tsconfig.json。

## 文件结构

```
frontend/src/
├── config/
│   └── mock.ts           # Mock 配置和数据（核心文件）
├── api/
│   ├── agent.ts          # Agent API（已支持 Mock）
│   ├── plan.ts        # Plan API（已支持 Mock）
│   └── task.ts           # Task API（已支持 Mock）
├── pages/
│   └── create/
│       ├── index.vue     # 智能体选择页面
│       └── task.vue      # 任务创建页面
└── utils/
    └── request.ts        # HTTP 请求封装
```

## 总结

- ✅ **简单切换**：只需修改一个配置文件
- ✅ **完整功能**：支持所有核心 API
- ✅ **真实体验**：模拟 API 延迟和响应
- ✅ **易于维护**：集中管理 Mock 数据
- ✅ **无缝对接**：切换到真实 API 无需修改业务代码
