# Mock 数据使用说明

## 概述

为了方便前端开发和测试，我们在首页添加了 Mock 数据功能。Mock 数据的结构与后端接口保持完全一致，可以无缝切换。

## 使用方式

### 切换 Mock 模式

在 `src/pages/index/index.vue` 中，通过 `USE_MOCK` 常量控制：

```typescript
// Mock 数据开关
const USE_MOCK = true  // true: 使用 Mock 数据, false: 使用真实接口
```

### Mock 数据结构

Mock 数据遵循后端 API 返回的 `Task` 接口结构：

```typescript
interface Task {
  id: number              // 任务ID
  planId: number       // 所属计划ID
  userId: number          // 用户ID
  title: string           // 任务标题
  description: string     // 任务描述
  status: 'pending' | 'in_progress' | 'completed' | 'cancelled'  // 任务状态
  scheduledAt: string     // 计划执行时间 (ISO 8601格式)
  completedAt?: string    // 完成时间 (可选)
  createdAt: string       // 创建时间
  updatedAt: string       // 更新时间
  plan?: Plan       // 关联计划信息 (可选)
}
```

## 当前 Mock 数据

按日期组织的任务数据，覆盖不同场景：

### 今天（0天偏移）- 进行中
1. **完成计划需求文档** - 待完成
2. **设计数据库表结构** - 已完成 ✓
3. **搭建后端开发环境** - 待完成

完成率：1/3 (33%)

### 昨天（-1天偏移）- 已完成
1. **晨跑30分钟** - 已完成 ✓
2. **健身房力量训练** - 已完成 ✓

完成率：2/2 (100%)

### 前天（-2天偏移）- 无任务
无任务数据

### 明天（+1天偏移）- 进行中
1. **学习Vue 3 Composition API** - 待完成
2. **实践TypeScript泛型** - 待完成

完成率：0/2 (0%)

## 功能特性

### 1. 日期切换功能

- **左右箭头切换日期**：点击左右箭头可以查看不同日期的任务
- **智能日期显示**：
  - 今天/昨天/明天：显示文字
  - 其他日期：显示 "月日 周几" 格式
- **天数状态标签**：
  - 🟢 **已完成**：该天所有任务都已完成
  - 🟠 **进行中**：该天有未完成的任务
  - ⚪ **无任务**：该天没有任务

### 2. Mock 模式下的功能

1. **按日期加载任务**
   - 根据选中日期动态加载对应任务
   - 支持前后切换不同天数
   - 数据按日期偏移量组织

2. **加载延迟模拟**
   - 数据加载延迟：300ms
   - 状态更新延迟：200ms
   - 真实还原网络请求体验

3. **完整的状态管理**
   - 支持任务状态切换（pending ↔ completed）
   - 自动更新 `completedAt` 时间戳
   - 实时更新完成进度和天数状态

4. **UI 交互反馈**
   - 显示加载状态
   - Toast 提示反馈
   - 动画效果展示
   - 状态标签颜色区分

## 切换到真实接口

当后端接口准备好后，只需两步：

1. 修改 `USE_MOCK` 为 `false`
2. 确保后端服务运行在 `http://localhost:8080`

```typescript
const USE_MOCK = false  // 切换到真实接口
```

## 后端接口对接

### 需要实现的接口

#### 1. 获取任务列表

```
GET /api/tasks?date=YYYY-MM-DD
```

**请求参数：**
- `date` (可选): 按日期过滤任务

**响应格式：**
```json
{
  "code": 0,
  "msg": "success",
  "data": [
    {
      "id": 1,
      "planId": 1,
      "userId": 1,
      "title": "任务标题",
      "description": "任务描述",
      "status": "pending",
      "scheduledAt": "2025-12-12T00:00:00Z",
      "createdAt": "2025-12-12T10:00:00Z",
      "updatedAt": "2025-12-12T10:00:00Z"
    }
  ]
}
```

#### 2. 更新任务状态

```
PUT /api/tasks/:id/status
```

**请求体：**
```json
{
  "status": "completed"  // pending | in_progress | completed | cancelled
}
```

**响应格式：**
```json
{
  "code": 0,
  "msg": "success",
  "data": {
    "id": 1,
    "planId": 1,
    "userId": 1,
    "title": "任务标题",
    "description": "任务描述",
    "status": "completed",
    "scheduledAt": "2025-12-12T00:00:00Z",
    "completedAt": "2025-12-12T11:30:00Z",
    "createdAt": "2025-12-12T10:00:00Z",
    "updatedAt": "2025-12-12T11:30:00Z"
  }
}
```

## 开发建议

1. **使用 Mock 数据开发**
   - 前端开发时使用 Mock 数据
   - 快速迭代 UI 和交互
   - 不依赖后端进度

2. **根据 Mock 数据完善后端**
   - Mock 数据结构即接口规范
   - 确保字段名称和类型一致
   - 保证时间格式统一（ISO 8601）

3. **测试切换**
   - Mock 模式测试完整功能
   - 真实接口测试联调
   - 确保两种模式表现一致

## 注意事项

1. **时间格式**
   - 统一使用 ISO 8601 格式
   - 示例：`2025-12-12T10:30:00Z`

2. **状态枚举**
   - 严格使用定义的状态值
   - pending, in_progress, completed, cancelled

3. **响应结构**
   - 统一的 ApiResponse 封装
   - code: 0 表示成功
   - data 字段包含实际数据

## 下一步

- [ ] 完善后端任务列表接口
- [ ] 完善后端任务状态更新接口
- [ ] 添加日期筛选功能
- [ ] 添加计划关联信息
- [ ] 实现任务排序和分页
