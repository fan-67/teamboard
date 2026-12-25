# TeamBoard Linux 生产部署与运维指南

TeamBoard 专为 Linux 单二进制与容器化部署优化，内存占用约 16 MiB，内置 SQLite 定时热备份与过期轮转。

---

## 方式一：systemd 单二进制部署（推荐）

```bash
# 1. 创建专用低权限用户与目录
sudo useradd -r -s /usr/sbin/nologin teamboard
sudo mkdir -p /opt/teamboard/{data,backups}

# 2. 下载 Release 二进制并校验 SHA256
VERSION=v0.3.2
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

### 从备份恢复（SQLite）
```bash
sudo systemctl stop teamboard
sudo cp /opt/teamboard/backups/teamboard-20261220-020000.db /opt/teamboard/data/teamboard.db
sudo rm -f /opt/teamboard/data/teamboard.db-wal /opt/teamboard/data/teamboard.db-shm
sudo chown teamboard:teamboard /opt/teamboard/data/teamboard.db
sudo systemctl start teamboard
```

### PostgreSQL 备份示例
```bash
pg_dump "$DATABASE_URL" -Fc -f "teamboard-$(date +%F).dump"
```
