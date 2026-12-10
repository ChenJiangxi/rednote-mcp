# 上游使用与客户端接入指南

本文件整理自上游项目 [`xpzouying/xiaohongshu-mcp`](https://github.com/xpzouying/xiaohongshu-mcp) 的多客户端配置、Docker 部署说明、社区教程索引与常见问题解答。本仓新增的多用户与热度追踪功能详见 [README.md](../README.md) 与 [CHANGES.md](../CHANGES.md)。

---

## 1. Docker 部署

仓库自带 `Dockerfile` 与 `docker/docker-compose.yml`（详细配置见 [docker/README.md](../docker/README.md)）：

```bash
# 本地构建镜像（包含本仓新增的 6 个多用户与热度追踪工具）
docker build -t rednote-mcp .

# 或使用 Docker Compose 启动
cd docker
docker compose up -d
docker compose logs -f
```

容器默认自动配置 Chrome 浏览器与中文字体，暴露 `18060` 端口供 HTTP MCP 连接；在 Docker 容器内访问宿主机服务时，请将 `localhost` 替换为 `http://host.docker.internal:18060/mcp`。

Windows 环境安装与排查请见 [docs/windows_guide.md](windows_guide.md)。

---

## 2. 更多 MCP 客户端接入

### Google Gemini CLI

在 `~/.gemini/settings.json` 或项目 `.gemini/settings.json` 中添加：

```json
{
  "mcpServers": {
    "rednote-mcp": {
      "httpUrl": "http://localhost:18060/mcp",
      "timeout": 30000
    }
  }
}
```

### Cline

在 Cline MCP 设置中添加：

```json
{
  "rednote-mcp": {
    "url": "http://localhost:18060/mcp",
    "type": "streamableHttp",
    "autoApprove": [],
    "disabled": false
  }
}
```

### 社区完整集成教程

- **[n8n 完整集成教程](../examples/n8n/README.md)** — 工作流自动化平台接入
- **[Cherry Studio 完整配置教程](../examples/cherrystudio/README.md)** — 桌面 AI 客户端配置
- **[Claude Code + Kimi K2 接入教程](../examples/claude-code/claude-code-kimi-k2.md)** — 命令行客户端集成
- **[AnythingLLM 完整指南](../examples/anythingLLM/readme.md)** — 多模态客户端与工作流扩展

---

## 3. 图文与视频发布规范

- **图文发布 (`publish_content`)**：支持 HTTP/HTTPS 链接与本地绝对路径（推荐使用本地绝对路径，避免网络抖动或外链失效，且路径尽量避免中文字符）。
- **视频发布 (`publish_with_video`)**：仅支持本地单个视频文件绝对路径，建议不超过 1 GB，需等待平台后台转码完成。
- **平台限额**：标题 ≤ 20 字，正文 ≤ 1000 字；添加合适标签有助于推荐分发。
- **单端登录限制**：小红书同一账号不允许在多个网页端同时登录，登录 MCP 后切勿在浏览器网页端重复登录同一账号（移动端 App 查看不受影响）。

---

## 4. 常见问题排查

**Q：接口返回发布成功，但主页看不到笔记？**
1. 使用有头模式 `go run . -headless=false` 观察真实浏览器页面状态；
2. 更换标题与正文内容重试，确认未触发网页端风控；
3. 检查图片体积是否过大、本地路径是否含特殊/中文字符，或网络图链接是否可访问。

**Q：检查登录用户名显示固定占位值？**
- 上游基础检查逻辑默认返回占位用户名，实际多用户会话请通过本仓新增的 `list_users` / `switch_user` 管理。

**Q：连接到 `http://localhost:18060/mcp` 失败？**
- 确认 `go run .` 已启动且 `18060` 端口未被占用；
- 在 Docker 容器环境中改用 `http://host.docker.internal:18060/mcp`；
- 在局域网或非本地客户端中改用宿主机 IPv4 地址。
