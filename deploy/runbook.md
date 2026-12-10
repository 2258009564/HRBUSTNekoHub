# HRBUSTNekoHub 运维手册（备份 / 发布 / 灾备 / 安全）

## 1. 目标与边界

| 指标 | 目标 |
| --- | --- |
| RPO | ≤ 6 小时（每 6 小时备份） |
| RTO | ≤ 2 小时（新服务器恢复） |
| 备份保留 | 14 天高频 + 8 周 + 6 个月 |
| 审计保留 | 180 天 |

- 资料文件存放在 Cloudflare R2，不随服务器消失。
- 服务器消失主要影响：PostgreSQL、`.env`/密钥配置、计算与 1Panel/nginx。
- 若某个**资料 R2 账号**丢失，对应文件无法从数据库恢复；这是已知残余风险。

## 2. 秘密清单

| 秘密 | 位置 | 轮换影响 |
| --- | --- | --- |
| `JWT_SECRET` | `.env` | 轮换后所有会话立即失效 |
| `STUDENT_ID_HASH_SALT` | `.env` | **不可随意轮换**，会破坏学号哈希比对 |
| `ADMIN_PASSWORD` | `.env` | 仅首次 seed 生效；已有管理员需在后台改密 |
| SMTP 授权码 | `.env` | 影响验证码邮件 |
| `S3_POOL_JSON` / S3 凭据 | `.env` | 影响资料上传/下载；务必纳入配置归档 |
| R2 备份 token | `backup.env` | 仅备份桶读写，泄露后立即在 Cloudflare 撤销 |
| `BACKUP_PASSPHRASE` | `backup.env` + 密码管理器 | 丢失则历史备份无法解密 |
| `SERVER_SSH_KEY` | GitHub Secrets | 轮换后更新 Secret 并移除旧公钥 |

`.env` 与 `backup.env` 权限必须为 `600`，且永远不进入 Git。

## 3. 日常备份

服务器安装：

```bash
sudo bash scripts/bootstrap-server.sh
sudo cp deploy/backup.env.example /opt/hrbust-nekohub/backup.env
sudo chmod 600 /opt/hrbust-nekohub/backup.env
# 填入 R2 备份桶凭据与 BACKUP_PASSPHRASE
sudo systemctl enable --now nekohub-backup.timer
```

手动执行与检查：

```bash
sudo -i
cd /opt/hrbust-nekohub
set -a; . ./backup.env; set +a
bash scripts/backup-db.sh
bash scripts/backup-config.sh
rclone lsf -R "$BACKUP_REMOTE/db" | tail
systemctl list-timers nekohub-backup.timer
journalctl -u nekohub-backup.service -n 100 --no-pager
```

1Panel 等价配置：计划任务 → Shell 脚本，每 6 小时执行
`/bin/bash /opt/hrbust-nekohub/scripts/backup-db.sh`，环境变量文件指向 `backup.env`。

## 4. 恢复演练（每月至少一次）

```bash
cd /opt/hrbust-nekohub
set -a; . ./backup.env; set +a
# 默认恢复到临时库 nekohub_restore
bash scripts/restore-db.sh --latest --yes
# 校验行数后清理
docker exec -u postgres nekohub-postgres dropdb -U nekohub nekohub_restore
```

生产恢复（仅在确认数据损坏时）：

```bash
docker compose stop backend
TARGET_DB=nekohub ALLOW_PROD_RESTORE=1 bash scripts/restore-db.sh --latest --yes
docker compose start backend
curl -fsS http://127.0.0.1:18086/api/ready
```

恢复后必须重新执行一次备份，并检查 R2 出现新对象。

## 5. 发布流程

### 5.1 例行低风险发布

1. 本地：`cd backend && go test ./...`；`cd admin && npm run type-check`。
2. 合并到 `main`，等待 `deploy-web` / `deploy-admin` / `deploy-backend` 完成。
3. 服务器执行：

```bash
bash /opt/hrbust-nekohub/scripts/release-verify.sh
```

### 5.2 高风险发布（含数据库结构变化）

```bash
cd /opt/hrbust-nekohub
bash scripts/release-preflight.sh   # 环境、磁盘、备份、探活
bash scripts/release-snapshot.sh    # 镜像 tag + 静态站快照 + R2 备份
# 触发 GitHub Actions 或手工替换镜像
bash scripts/release-verify.sh
```

观察 30 分钟后结束。失败时：

```bash
bash scripts/release-rollback.sh <snapshot-ts>
```

### 5.3 回滚说明

- 后端：优先使用 `rollback-<ts>` 本地镜像；没有快照时 `git checkout <上一提交>` 重新触发 `deploy-backend.yml`。
- 前端/管理端：优先用静态站快照；没有快照时 `git checkout <上一版本>` 后重新触发对应 workflow，或本地 `npm run build` 后上传。
- 数据库迁移只做**加列/加表**，禁止同一发布删列或改列名；旧镜像必须能读新表。
- 单实例 `docker compose up -d` 有秒级中断，属于已知限制。

## 6. 供应商消失 / 新服务器恢复（RTO ≤ 2h）

1. 新建 VPS（Ubuntu 22.04/24.04），只开放 22/80/443。
2. 安装 Docker 与 1Panel（或 nginx）。
3. `git clone` 仓库，执行 `sudo bash scripts/bootstrap-server.sh`。
4. 从密码管理器恢复 `/opt/hrbust-nekohub/backup.env`（600）。
5. 下载最新配置归档并解密：

```bash
rclone copyto "$BACKUP_REMOTE/config/<最新>.tar.gz.enc" ./config.tar.gz.enc
openssl enc -d -aes-256-cbc -pbkdf2 -iter 200000 -md sha256 \
  -pass env:BACKUP_PASSPHRASE -in config.tar.gz.enc | tar xzf - -C /opt/hrbust-nekohub
chmod 600 /opt/hrbust-nekohub/.env /opt/hrbust-nekohub/backup.env
```

6. 启动数据库并恢复最新 DB 备份：

```bash
cd /opt/hrbust-nekohub
docker compose up -d postgres
set -a; . ./backup.env; set +a
TARGET_DB=nekohub ALLOW_PROD_RESTORE=1 bash scripts/restore-db.sh --latest --yes
```

7. 更新 GitHub `SERVER_HOST` Secret，触发三个部署工作流；或本地构建后手工部署。
8. 切换 DNS A/AAAA，重新签发 TLS。
9. 校验：`/api/ready`、目录浏览、登录、下载、上传预签名。
10. 轮换 `SERVER_SSH_KEY`；按需轮换 `JWT_SECRET`（会使所有会话失效）。

## 7. 安全配置

- 生产启动会拒绝：弱 `JWT_SECRET`、默认数据库密码、`CORS_ALLOW_ORIGINS` 通配或非 HTTPS。
- `TRUSTED_PROXIES` 默认 `127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7`；1Panel 必须透传 `X-Forwarded-For`（见 `deploy/nginx/api-proxy.conf`），上线后抽查审计日志中的 `ip`。后端容器端口只发布在宿主机 `127.0.0.1:18086`，nginx 回源时来源地址是 Docker 网桥网关（如 `172.20.0.1`），因此**不能只填 `127.0.0.1`**，否则 Gin 会忽略转发头，审计与限流全部落到代理 IP。若日志出现 `reverse proxy is not forwarding the client IP` 告警，说明 nginx 未设置转发头。
- 审计日志的 IP 归属地由 `IP_GEO_API_URL`（默认 `https://ipwho.is/{ip}?lang=zh-CN`）在读取时反查并缓存，`IP_GEO_ENABLED=false` 或模板留空即关闭；反查失败只留空归属地，不影响列表。内网/回环地址直接显示为「内网地址」且不会发起外部请求。
- 若站点再经过 Cloudflare 代理，`X-Forwarded-For` 最右侧会是 Cloudflare 边缘 IP，导致限流把所有用户当成同一来源。此时需在 1Panel/nginx 启用 `real_ip_header CF-Connecting-IP` 并把 Cloudflare 回源段加入 `TRUSTED_PROXIES`，或直接让 nginx 用 `CF-Connecting-IP` 覆盖 `X-Forwarded-For`。
- 密码策略：至少 8 位、同时含字母和数字；JWT 普通用户 72h、管理员 12h；改密后旧 token 立即失效。
- 容器：非 root、`cap_drop: ALL`、`no-new-privileges`、只读根文件系统、日志轮转 10m×3。
- 管理后台的写操作与登录/注册/认证/举报/删除都会进入审计日志（180 天）。
- 定期执行 `bash scripts/security-check.sh`（`go vet`、`govulncheck`、`npm audit`）。
- 依赖更新由 `.github/dependabot.yml` 每周提出 PR，合并前跑完整测试。

## 8. 事件处置

### 密钥泄露

1. 立即在 Cloudflare 撤销 R2 token；在 GitHub 删除并重建 `SERVER_SSH_KEY`。
2. 轮换 `JWT_SECRET`（全员下线）、SMTP 授权码、管理员密码。
3. 从泄露时间点之前的备份恢复数据库，并检查审计日志中的异常 IP/操作。
4. `STUDENT_ID_HASH_SALT` 泄露需要重新认证全部用户，谨慎评估后再执行。

### 服务器被入侵

1. 断开公网/停机，保留磁盘快照用于取证。
2. 在新服务器按第 6 节恢复，不复用旧系统和旧密钥。
3. 轮换所有秘密；检查 `audit_logs`、`moderation_logs`、`agent_upload_keys`。
4. 通知用户并评估是否需要强制改密。

### 备份连续失败

1. `journalctl -u nekohub-backup.service` 查看原因（磁盘、rclone、口令、容器）。
2. 手动运行 `backup-db.sh`，确认 R2 出现新对象。
3. 超过 26 小时无备份视为 P0，禁止继续发布。
