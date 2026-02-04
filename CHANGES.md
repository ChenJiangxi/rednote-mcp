# xiaohongshu-mcp 改造说明

## 新增功能

### 1. 多用户支持

**改动文件：** `cookies/cookies.go`

- **多用户 cookies 存储**：cookies 按用户隔离存储为 `cookies/{user_id}.json`
- **环境变量**：`COOKIES_DIR` 可指定 cookies 目录
- **向后兼容**：自动检测旧路径 `cookies.json`，无缝迁移

**新增 API：**
- `list_users` - 列出所有已登录用户
- `switch_user` - 切换当前用户

### 2. 帖子统计功能

**新增文件：** `data/store.go`

- `PostStore` - 帖子数据持久化存储（JSON 文件）
- 支持保存、查询帖子热度快照
- 自动计算统计摘要（均值、最大值、趋势）

**新增类型：**
- `PostStats` - 单次统计快照
- `PostAnalytics` - 帖子分析结果
- `StatsSummary` - 统计摘要

### 3. 帖子热度追踪

**新增文件：** `xiaohongshu/post_analytics.go`

- `PostAnalyticsAction` - 帖子分析动作
- `UserPosts()` - 获取当前用户所有帖子
- `PostDetail()` - 获取单个帖子详情

**新增 MCP 工具：**
- `get_my_posts` - 获取我的所有帖子（含统计）
- `track_post` - 追踪指定帖子热度
- `get_post_analytics` - 获取用户帖子分析
- `get_post_history` - 获取帖子历史记录

---

## 文件变更清单

| 文件 | 变更类型 | 说明 |
|------|----------|------|
| `cookies/cookies.go` | 修改 | 支持多用户存储 |
| `data/store.go` | 新增 | 热度追踪存储模块 |
| `xiaohongshu/post_analytics.go` | 新增 | 帖子分析动作 |
| `service.go` | 修改 | 添加新服务方法 |
| `mcp_handlers.go` | 修改 | 添加新处理器 |
| `mcp_server.go` | 修改 | 注册新 MCP 工具 |

---

## 使用示例

### 获取当前用户所有帖子

```json
{
  "name": "get_my_posts",
  "arguments": {}
}
```

返回：
```json
{
  "feeds": [...],
  "count": 15,
  "total_likes": 1234,
  "total_collects": 567,
  "total_comments": 89
}
```

### 追踪帖子热度

```json
{
  "name": "track_post",
  "arguments": {
    "note_id": "xxxxxxxxxxxxxxxxxx",
    "xsec_token": "xxxxxxxx"
  }
}
```

### 获取帖子分析

```json
{
  "name": "get_post_analytics",
  "arguments": {}
}
```

### 多用户切换

```json
{
  "name": "switch_user",
  "arguments": {
    "user_id": "user_001"
  }
}
```

---

## 目录结构

```
xiaohongshu-mcp/
├── cookies/
│   └── cookies.go      # 多用户 cookies 管理
├── data/
│   └── store.go        # 热度追踪存储
├── xiaohongshu/
│   ├── post_analytics.go  # 帖子分析动作
│   └── ...              # 原有文件
├── service.go           # 新增服务方法
├── mcp_handlers.go      # 新增处理器
└── mcp_server.go        # 注册新工具
```

---

## 注意事项

1. **首次运行**：会自动创建 `cookies/` 和 `data/` 目录
2. **历史数据**：存储在 `data/{user_id}_posts.json`
3. **切换用户**：需要先登录目标用户，切换后才生效
4. **趋势分析**：需要至少 2 条历史记录才能生成趋势对比

---

## 下一步

集成到 NoteTrial：
1. 修改 NoteTrial 的 MCP 连接配置，支持多用户
2. 添加用户管理界面
3. 集成热度追踪到自动监控模块
