# TeamBoard Linux 生产部署与运维指南

TeamBoard 专为 Linux 单二进制与容器化部署优化，内存占用约 16 MiB，内置 SQLite 定时热备份与过期轮转。

---

## 方式一：systemd 单二进制部署（推荐）

```bash
# 1. 创建专用低权限用户与目录
sudo useradd -r -s /usr/sbin/nologin teamboard
sudo mkdir -p /opt/teamboard/{data,backups}

# 2. 下载 Release 二进制并校验 SHA256
VERSION=v0.3.3
sudo curl -fsSL -o /opt/teamboard/teamboard \
  "https://github.com/fan-67/teamboard/releases/latest/download/teamboard-${VERSION}-linux-amd64"
sudo chmod +x /opt/teamboard/teamboard

# 3. 创建生产配置文件
cat <<EOF | sudo tee /opt/teamboard/.env
APP_ENV=production
HOST=127.0.0.1
PORT=8000
SECRET_KEY=$(openssl rand -hex 32)
COOKIE_SECURE=true
DB_DRIVER=sqlite
SQLITE_DB_PATH=/opt/teamboard/data/teamboard.db
BACKUP_ENABLED=true
BACKUP_DIR=/opt/teamboard/backups
BACKUP_INTERVAL_HOURS=24
BACKUP_RETAIN_DAYS=14
EOF
sudo chown -R teamboard:teamboard /opt/teamboard
sudo chmod 600 /opt/teamboard/.env

# 4. 注册并启动 systemd 服务
sudo cp deploy/teamboard.service /etc/systemd/system/teamboard.service
sudo systemctl daemon-reload
sudo systemctl enable --now teamboard
sudo systemctl status teamboard
```

启动后访问你的域名，系统将自动进入 **`/setup` 首次初始化向导** 创建首个管理员账号。

---

## 方式二：Docker Compose 部署

```bash
# SQLite 单容器模式（自动备份保存在 teamboard_backups 卷）
SECRET_KEY="$(openssl rand -hex 32)" \
docker compose -f deploy/docker-compose.yml up -d --build

# PostgreSQL 17 模式
DB_DRIVER=postgres \
DATABASE_URL="postgres://teamboard:change-this-password@postgres:5432/teamboard?sslmode=disable" \
POSTGRES_PASSWORD="change-this-password" \
SECRET_KEY="$(openssl rand -hex 32)" \
docker compose -f deploy/docker-compose.yml --profile postgres up -d --build
```

---

## 反向代理与 HTTPS

- **Caddy（最简自动 HTTPS）**：参考 `deploy/Caddyfile.example`（已配置 `flush_interval -1` 保障 SSE 实时推送）。
- **Nginx**：参考 `deploy/nginx.conf.example`（已为 `/api/events` 配置 `proxy_buffering off` 与长连接超时）。

---

## 自动备份与灾难恢复

### 自动定时热备份（SQLite 内置）
TeamBoard 主进程内置定时热备份协程（`VACUUM INTO`，无需停服、无需外部 crontab）：
- 默认每 **24 小时** 备份一次到 `BACKUP_DIR`（`backups/teamboard-YYYYMMDD-HHMMSS.db`）；
- 自动清理超过 **14 天** 的历史备份；
- 管理员也可以在 **管理后台 → 后台概览 → 数据备份** 一键手动热备份、下载或清理。

### 从备份安全恢复（SQLite）

内置 `teamboard restore` 会先对快照执行 `PRAGMA integrity_check` 与结构校验，再自动把现网库另存为 `.pre-restore-*.db`，最后原子替换并清理 `-wal/-shm`：

```bash
sudo systemctl stop teamboard
cd /opt/teamboard
sudo -u teamboard ./teamboard restore backups/teamboard-20261220-020000.db
sudo systemctl start teamboard
```

### 一键安装、自更新与体检（Linux）

```bash
# 1. Linux 单二进制一键安装（自动校验 SHA-256、生成 SECRET_KEY 并配置 systemd）
curl -fsSL https://raw.githubusercontent.com/fan-67/teamboard/main/deploy/install.sh | sudo bash

# 2. 安全升级（升级前自动热备份 SQLite + 强制校验 SHA256SUMS.txt + 原子替换）
cd /opt/teamboard
sudo ./teamboard upgrade --check          # 仅检查是否有新版本
sudo ./teamboard upgrade                  # 下载校验并替换当前二进制
sudo systemctl restart teamboard

# 或使用通用升级脚本（自动识别 systemd 单二进制 / Docker Compose）
sudo bash deploy/upgrade.sh

# 3. 运维体检（检查 DB 连通性、密钥强度、HTTPS Cookie、备份与上传目录）
cd /opt/teamboard && sudo -u teamboard ./teamboard doctor
```

> 若服务器位于离线内网，可在 `.env` 中设置 `UPDATE_CHECK_ENABLED=false` 关闭后台在线版本检测。
> Docker 部署如需定时自动拉取最新镜像，可使用可选 Profile：`docker compose -f deploy/docker-compose.yml --profile autoupdate up -d`。

### PostgreSQL 备份示例
```bash
pg_dump "$DATABASE_URL" -Fc -f "teamboard-$(date +%F).dump"
```
