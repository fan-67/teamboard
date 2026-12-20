# 安全策略（Security Policy）

## 支持的版本

| 版本 | 是否提供安全更新 |
| :--- | :--- |
| `v0.2.x`（当前最新） | ✅ 支持 |
| `< v0.2.0` | ❌ 不再维护 |

---

## 报告安全漏洞

如果您发现 TeamBoard 的安全漏洞（例如鉴权绕过、越权访问、SSRF、XSS、SQL 注入、路径穿越等），**请勿直接提交公开 Issue**。

请通过以下任一私密渠道联系维护者：
1. **GitHub Security Advisories（推荐）**：在仓库顶部点击 **Security → Advisories → Report a vulnerability** 提交私密漏洞报告。
2. 如无法使用 GitHub Advisories，请在 Issue 中仅留言请求私密联系方式，切勿贴出 PoC 或敏感细节。

我们会在 **48 小时内** 确认收到，并尽快评估、修复及协调披露。

---

## 生产部署安全基线

部署到公网 Linux 服务器时，请务必满足以下安全要求：

1. **强随机密钥**：`APP_ENV=production` 下必须配置至少 32 字节随机 `SECRET_KEY`（`openssl rand -hex 32`）。
2. **HTTPS 与安全 Cookie**：前置 Caddy 或 Nginx 启用 HTTPS，并保持 `COOKIE_SECURE=true`。
3. **无默认弱口令**：切勿在生产环境使用弱密码初始化；默认部署应通过首次访问 `/setup` 设置强管理员密码。
4. **内网 SSRF 防护**：默认禁止 Webhook 访问回环与私有内网地址（`ALLOW_PRIVATE_WEBHOOKS=false`），仅在完全受控内网环境下按需开启。
5. **最小权限运行**：Linux 部署建议使用 `deploy/teamboard.service`（非 root 用户 + `ProtectSystem=strict` + `NoNewPrivileges=true`）或官方非 root Docker 镜像。
6. **定期热备份**：保持内置 SQLite 定时热备份开启（`BACKUP_ENABLED=true`）并将备份目录纳入异地灾备。

---

## 内置安全机制概览

- **鉴权与会话**：服务端不透明 Session Token（数据库仅存储 SHA-256 哈希）、`HttpOnly; SameSite=Lax`（生产 `Secure`）、成员停用或重置密码即时吊销全部会话。
- **防暴力破解与枚举**：bcrypt 密码哈希、防计时枚举 dummy 校验、IP/账号双维度滑动窗口登录限流（429）。
- **权限隔离**：前台工作台与独立管理后台（`/admin/*`）分离，后台写操作强制校验 `RequireAdmin`；流程模板固定审批链由后端强制执行，防止客户端篡改与普通成员自审。
- **自动化与外部集成安全**：无代码自动化采用声明式引擎（无服务端任意代码执行），内置防死循环守卫；Webhook 内置 SSRF 校验、重定向 IP 校验与 HMAC-SHA256 签名；备份下载/删除内置严格路径穿越防护。
