<p align="center">
  <img src="docs/media/architecture.jpg" alt="rednote-mcp 多用户与热度追踪架构总览" width="920" />
</p>

<h1 align="center">rednote-mcp</h1>

<p align="center">
  <strong>小红书 MCP 服务增强版 —— 支持多账号会话隔离、发帖统计与热度历史追踪</strong><br />
  <sub>Extended Model Context Protocol (MCP) server for Xiaohongshu (RedNote) in Go, adding multi-user cookie isolation, post analytics, and engagement trend tracking on top of <code>xpzouying/xiaohongshu-mcp</code>.</sub>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square" alt="Go" />
  <img src="https://img.shields.io/badge/MCP%20Tools-19%20(%2B6%20Extended)-e11d48?style=flat-square" alt="19 MCP Tools" />
  <img src="https://img.shields.io/badge/Transport-Streamable%20HTTP%20%3A18060-1f2937?style=flat-square" alt="Streamable HTTP" />
  <img src="https://img.shields.io/badge/Upstream-xiaohongshu--mcp-64748b?style=flat-square" alt="Upstream" />
</p>

<p align="center">
  <a href="#本仓新增能力">新增能力</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#全部-mcp-工具19-个">19 个 MCP 工具</a> ·
  <a href="#客户端接入">客户端接入</a> ·
  <a href="#调用示例">调用示例</a> ·
  <a href="CHANGES.md">改造说明</a> ·
  <a href="docs/UPSTREAM_GUIDE.md">进阶与社区指南</a>
</p>

---

## 本仓新增能力

在 [`xpzouying/xiaohongshu-mcp`](https://github.com/xpzouying/xiaohongshu-mcp) 原有小红书登录、图文/视频发布、检索与互动能力之上，本仓重点扩展了面向**多账号矩阵运营**与 **[NoteTrial](https://github.com/ChenJiangxi/NoteTrial) 热度监测回流**的两组核心模块（完整代码变更见 [CHANGES.md](CHANGES.md)）：

| 扩展模块 | 核心改动 | 解决的问题 |
| --- | --- | --- |
| **多用户会话隔离** | `cookies/cookies.go` · 新增 `list_users` / `switch_user` | 按 `cookies/{user_id}.json` 独立保存不同账号 Cookie，支持 `COOKIES_DIR` 环境变量并自动兼容旧版 `cookies.json` 迁移 |
| **发帖统计与热度追踪** | `data/store.go` · `xiaohongshu/post_analytics.go` · 新增 `get_my_posts` / `track_post` / `get_post_analytics` / `get_post_history` | 持久化保存单篇笔记的点赞/收藏/评论/分享快照至 `data/{user_id}_posts.json`，自动汇总均值、峰值与多时点走势 |

---

## 快速开始

### 1. 源码运行（推荐，包含本仓全部 19 个工具）

```bash
git clone https://github.com/ChenJiangxi/rednote-mcp.git
cd rednote-mcp

# 第一步：登录并保存小红书账号 Cookie（首次运行会自动下载无头浏览器）
go run cmd/login/main.go

# 第二步：启动 MCP 服务（默认无头模式，监听 http://localhost:18060/mcp）
go run .

# 调试或排查发布问题时可开启浏览器界面
go run . -headless=false
```

### 2. 验证 MCP 服务

```bash
# 方式一：curl 验证 Streamable HTTP 初始化
curl -X POST http://localhost:18060/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"initialize","params":{},"id":1}'

# 方式二：使用官方 MCP Inspector 查看 19 个已注册工具
npx @modelcontextprotocol/inspector
```

> Docker 构建与 Windows 环境说明见 [docker/README.md](docker/README.md) 与 [docs/windows_guide.md](docs/windows_guide.md)。

---

## 全部 MCP 工具（19 个）

### 本仓新增工具（6 个）

| 工具名 | 说明 | 关键参数 |
| --- | --- | --- |
| `list_users` | 列出所有已登录用户（多用户模式） | 无 |
| `switch_user` | 切换当前操作用户并加载对应 Cookie | `user_id` |
| `get_my_posts` | 获取当前登录用户全部笔记及总获赞/收藏/评论统计 | 无 |
| `track_post` | 采集指定笔记当前热度并追加至本地历史快照 | `note_id`, `xsec_token` |
| `get_post_analytics` | 输出当前账号的统计摘要（总量、均值）与趋势分析 | 无 |
| `get_post_history` | 查询指定笔记的历史热度记录（需先调用 `track_post`） | `note_id` |

### 上游核心工具（13 个）

| 分类 | 工具名 | 说明 |
| --- | --- | --- |
| **登录认证** | `check_login_status` · `get_login_qrcode` · `delete_cookies` | 检查登录态、获取 Base64 登录二维码、重置 Cookie |
| **内容发布** | `publish_content` · `publish_with_video` | 发布图文（本地绝对路径或 HTTP 链接）与本地单个视频 |
| **检索浏览** | `list_feeds` · `search_feeds` · `get_feed_detail` · `user_profile` | 首页推荐流、关键词搜索、笔记详情及评论、用户主页 |
| **社交互动** | `post_comment_to_feed` · `reply_comment_in_feed` · `like_feed` · `favorite_feed` | 发表/回复评论、点赞/取消点赞、收藏/取消收藏 |

---

## 客户端接入

服务监听地址：`http://localhost:18060/mcp`（Docker 容器内访问宿主机可使用 `http://host.docker.internal:18060/mcp`）。

- **Claude Code CLI**
  ```bash
  claude mcp add --transport http rednote-mcp http://localhost:18060/mcp
  ```
- **Cursor**（`.cursor/mcp.json` 或 `~/.cursor/mcp.json`）
  ```json
  {
    "mcpServers": {
      "rednote-mcp": {
        "url": "http://localhost:18060/mcp",
        "description": "小红书内容发布与热度追踪服务"
      }
    }
  }
  ```
- **VS Code**（`.vscode/mcp.json`）
  ```json
  {
    "servers": {
      "rednote-mcp": {
        "url": "http://localhost:18060/mcp",
        "type": "http"
      }
    },
    "inputs": []
  }
  ```

Gemini CLI、Cline、n8n、Cherry Studio 与 AnythingLLM 的详细配置见 [docs/UPSTREAM_GUIDE.md](docs/UPSTREAM_GUIDE.md) 及 [`examples/`](examples/) 目录。

---

## 调用示例

```json
// 1. 切换账号
{ "name": "switch_user", "arguments": { "user_id": "user_001" } }

// 2. 获取当前账号全部发帖与互动汇总
{ "name": "get_my_posts", "arguments": {} }

// 3. 记录某篇笔记当前热度快照
{ "name": "track_post", "arguments": { "note_id": "<note_id>", "xsec_token": "<xsec_token>" } }

// 4. 获取账号整体热度分析与趋势报告（需至少 2 条历史记录）
{ "name": "get_post_analytics", "arguments": {} }
```

<details>
<summary><b>展开查看 MCP Inspector 与发布演示图</b></summary>

- MCP Inspector 工具检查：

  ![配置 MCP Inspector](assets/inspect_mcp.png)

- 检查登录状态与发布图文：

  ![检查登录状态](assets/check_login.gif)
  ![发布图文](assets/inspect_mcp_publish.gif)

- 关键词搜索结果：

  ![搜索内容](assets/search_result.png)

</details>

---

## 使用注意事项

1. **目录与持久化**：首次运行自动创建 `cookies/` 与 `data/` 目录；多账号 Cookie 存放在 `cookies/{user_id}.json`（可通过 `COOKIES_DIR` 覆盖），热度历史存放在 `data/{user_id}_posts.json`。
2. **小红书平台限制**：标题不超过 **20 字**、正文不超过 **1000 字**；同一账号切勿在多个网页端同时登录，否则会将 MCP 会话踢出（手机 App 端查看不受影响）。
3. **合规声明**：本项目仅用于学习与技术研究，请遵守小红书平台规则及相关法律法规。

---

## 项目结构与致谢

```text
rednote-mcp/
├── cookies/cookies.go           # 多用户 Cookie 隔离与旧路径兼容
├── data/store.go                # PostStore 热度快照持久化与趋势统计
├── xiaohongshu/
│   ├── post_analytics.go        # 当前账号帖子拉取与详情采集
│   └── ...                      # 登录、发布、搜索、评论与互动动作
├── service.go                   # 业务服务层
├── mcp_server.go / mcp_handlers.go  # 19 个 MCP 工具注册与处理器
├── cmd/login/main.go            # 独立扫码登录工具
├── CHANGES.md                   # 本仓多用户与热度追踪详细改造说明
└── docs/UPSTREAM_GUIDE.md       # 上游完整文档、客户端教程与 FAQ
```

本仓基于 **[xpzouying/xiaohongshu-mcp](https://github.com/xpzouying/xiaohongshu-mcp)** 二次开发，感谢上游作者与社区贡献者的开源工作。
