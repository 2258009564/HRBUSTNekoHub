# 理工猫咖（HRBUSTNekoHub）

面向哈尔滨理工大学的课程学习资料共享平台，采用 **Go 后端 + PostgreSQL + S3/Cloudflare R2 多号存储池直传 + Vue 3 双端（用户端 / 独立管理后台）** 架构设计，前后端完全分离，界面基于自研 **Material Design 3 Expressive (`m3`)** 组件与设计令牌系统构建。

---

## 核心特性

### 1. 专业与课程目录体系
- **幂等预置数据**：后端启动时通过 `AutoMigrate` 自动建表，并幂等写入覆盖全校各学院的 **70 个本科专业**、**公共基础与通识（`GENERAL`）** 分类以及 **35 门常见公共基础课/专业课**（见 [`backend/internal/seed/seed.go`](backend/internal/seed/seed.go)）。
- **多维度筛选与搜索**：支持按学院、专业、年级（大一～大四、通用）及关键词检索，支持游客匿名浏览目录（不暴露下载链接）。
- **社区共建目录**：已认证且未被禁言的用户可在上传流程中补充缺失的自定义专业与课程。

### 2. S3 / Cloudflare R2 多存储桶池与客户端直传/直下
- **多账号容量池调度**：支持通过 `S3_POOL_JSON` 配置多个 S3 兼容存储桶（例如多个 10GB 免费额度的 Cloudflare R2 账号），也可通过单桶环境变量回退配置；上传时自动选择剩余配额（`quota_bytes - used_bytes`）最充裕的启用存储桶。
- **浏览器直传对象存储**：上传请求先向后端申请 15 分钟有效期的预签名 `PUT` URL，由浏览器直传至对象存储，完成后调用确认接口执行 `HeadObject` 校验并原子更新资料状态与存储桶已用容量。
- **限时临时签名下载**：下载接口按次签发短期预签名 `GET` URL（默认 `60` 秒，支持在 `15~600` 秒范围内配置），响应附带 `attachment` 下载头与 `private, no-store` 缓存控制，避免固定直链泄露与后端带宽中转，并内置下载频控（单用户每分钟最多 15 次、同一资料 5 秒冷却）。
- **格式与大小限制**：默认单文件上限 `100MB`（可通过 `MAX_UPLOAD_SIZE_MB` 调整），支持 `.pdf`、`.doc`、`.docx`、`.ppt`、`.pptx`、`.xls`、`.xlsx`、`.zip`、`.rar`、`.7z`、`.md`、`.txt`、`.png`、`.jpg`、`.jpeg`。

### 3. 账号体系与分级权限
- **邮箱验证码注册与 JWT 认证**：支持基于 SMTP TLS（默认适配 QQ 邮箱 `smtp.qq.com:465`）发送 6 位注册验证码（10 分钟有效、60 秒防刷限制），配合 `JWT` 完成会话鉴权。
- **统一校园身份认证与学号防滥用**：抽象 `VerificationProvider` 与统一落库链路（`VerifyUserWithStudentID`），首批支持 `@stu.hrbust.edu.cn` 校内邮箱自助验证码认证并预留统一身份认证（`sso`）与管理员核验（`manual`）渠道；所有渠道统一以 `HMAC-SHA256` 加盐哈希保存 `student_id_hash` 并锁定封禁账号学号，数据库不保存明文学号与明文校内邮箱。
- **细粒度状态与权限隔离**：支持 `verified`、`verified_banned`、`banned`、`none` 状态徽章：
  - **游客**：浏览公开目录与资料详情。
  - **登录用户（含被禁言用户）**：下载资料、提交举报、管理个人资料与自己上传的资料。
  - **已认证且未禁言用户**：上传学习资料、创建自定义专业与课程。
  - **管理员**：访问独立管理后台执行全量审核与运维操作。

### 4. 独立管理控制台（`admin/`）
- **举报审核**：查看并单个/批量处理用户举报（支持内容不符 `mismatch`、侵权 `copyright`、垃圾广告 `spam`、违法违规 `illegal`、其他 `other`），可执行删档或驳回。
- **资料管理**：全局检索、按状态筛选、单个或批量删除资料并同步清理对象存储文件与释放存储桶配额。
- **用户治理**：按用户列表管理认证状态（`verify`）与禁言状态（`ban`）。
- **R2 多号池运维**：在线新增存储桶、调整启停与配额上限，支持按活跃资料重新核算实际已用字节数（`recalculate`）。
- **课程批量导入**：支持通过 JSON 数组批量导入课程数据。
- **审计日志**：独立「审计日志」页，覆盖管理员写操作、登录/注册/重置密码/校园认证事件，以及上传确认、资料删除、举报、评论删除等用户关键操作；支持按分类、动作、结果、日期区间与关键词筛选。

### 5. Material Design 3 Expressive (`m3`) 与主题系统
- **统一设计语言**：以 `#4355B9` 为品牌种子色，提供浅色/暗色模式切换、系统配色跟随与首屏防闪白脚本。
- **组件单向同步**：用户端（`frontend/src/m3`）与管理台（`admin/src/m3`）各自保留独立依赖树，可通过 [`scripts/sync-m3.mjs`](scripts/sync-m3.mjs) 按文件 SHA-256 哈希增量同步，避免双端漂移。

---

## 技术栈

| 模块 | 技术选型 | 说明 |
| --- | --- | --- |
| **后端服务** | Go 1.25 · Gin · GORM · AWS SDK Go v2 · `golang-jwt/jwt/v5` | REST API、JWT 鉴权、S3 预签名、SMTP 邮件与种子数据初始化 |
| **数据库** | PostgreSQL 16 (`postgres:16-alpine`) | 持久化用户、验证码、专业/课程、存储桶池、资料与举报记录 |
| **对象存储** | Cloudflare R2 / MinIO / 任意 S3 兼容服务 | 支持多账号存储池负载均衡与浏览器直传/直下 |
| **用户端前端** | Vue 3.5 · TypeScript 5.7 · Vite 5 · Tailwind CSS v4 · Pinia · Vue Router | 资料目录检索、分步直传弹窗、个人中心、M3E 组件库 |
| **管理后台** | Vue 3.5 · TypeScript 5.7 · Vite 5 · Tailwind CSS v4 · Pinia · Vue Router | 举报审核、资料管理、用户治理、存储桶池与课程批量导入 |
| **容器化** | Docker · Docker Compose | 一键编排 PostgreSQL 与 Go 后端服务 |

---

## 目录结构

```text
HRBUSTNekoHub/
├── admin/                  # 独立管理控制台（Vue 3 + Vite，默认开发端口 5174）
│   ├── src/api/            # 管理端 API 封装
│   ├── src/layouts/        # 管理端导航壳（MNavigationRail / MTopAppBar）
│   ├── src/m3/             # 同步自 frontend/src/m3 的 M3E 组件与设计令牌
│   └── src/views/          # 举报审核、资料管理、用户、存储池、课程导入页面
├── backend/                # Go 后端服务（默认容器端口 8080，Compose 映射 18086）
│   ├── cmd/server/         # 服务入口（迁移、Seed、路由启动）
│   ├── internal/config/    # 环境变量与存储池种子解析
│   ├── internal/handler/   # 认证、目录、资料直传/下载、管理台接口处理器
│   ├── internal/middleware/# JWT 鉴权、认证/禁言/管理员守卫、CORS 中间件
│   ├── internal/model/     # GORM 数据模型定义
│   ├── internal/pkg/       # jwtutil / mailer / s3util 多桶池工具
│   ├── internal/router/    # Gin 路由注册
│   ├── internal/seed/      # 专业、课程、初始管理员与存储桶幂等初始化
│   └── Dockerfile          # 多阶段 Alpine 构建配置
├── frontend/               # 用户端 Web 应用（Vue 3 + Vite，默认开发端口 5173）
│   ├── scripts/            # M3E 色板与弹簧动效生成脚本（gen-palette.mjs）
│   └── src/                # 目录侧边栏、资料列表、直传弹窗、认证与个人资料页
├── scripts/
│   └── sync-m3.mjs         # 将 frontend/src/m3 增量同步至 admin/src/m3
├── .github/
│   └── workflows/
│       └── deploy.yml      # GitHub Actions 自动构建与部署工作流
├── .env.example            # 环境变量模板
├── .gitignore              # Git 忽略规则
├── docker-compose.yml      # 本地开发编排（PostgreSQL + Backend 构建）
├── docker-compose.prod.yml # 生产环境编排（使用预构建镜像，不触发本地编译）
├── LICENSE                 # MIT 开源许可证
└── README.md
```

---

## 快速开始

### 前置依赖
- **Docker** 与 **Docker Compose**（推荐用于启动 PostgreSQL 与后端）
- **Node.js**（18+ / 20+）与 `npm`（用于启动或构建 `frontend` 与 `admin`）
- **Go 1.25+**（仅在宿主机直接运行后端或执行后端单元测试时需要）
- **S3 兼容对象存储**（如 Cloudflare R2、MinIO 等，若使用浏览器直传需在存储桶配置对应前端域名的 CORS 规则，放行 `PUT` / `GET` / `HEAD`）

### 1. 准备环境变量

复制环境变量模板并按实际情况修改配置：

```bash
cp .env.example .env
```

Windows PowerShell：

```powershell
Copy-Item .env.example .env
```

关键配置项说明（完整列表见 [`.env.example`](.env.example)）：

| 变量名 | 默认值 / 示例 | 说明 |
| --- | --- | --- |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `nekohub` | PostgreSQL 账号、密码与库名 |
| `APP_PORT` / `APP_ENV` | `8080` / `development` | 后端监听端口与运行模式（`production` 启用 Gin Release 模式） |
| `JWT_SECRET` | — | JWT 签名密钥，**生产环境务必替换为高强度随机字符串** |
| `STUDENT_ID_HASH_SALT` | — | 学号加盐哈希（`HMAC-SHA256`）服务端密钥，**生产环境必填且禁止使用默认值** |
| `CORS_ALLOW_ORIGINS` | `http://localhost:5173,...` | 逗号分隔的允许跨域来源列表 |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` / `ADMIN_NICKNAME` | `admin@hrbust-nekohub.local` | 首次启动幂等创建的管理员账号，**生产环境务必修改密码** |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_USE_TLS` | `smtp.qq.com` / `465` / `true` | 注册邮箱验证码 SMTP 配置 |
| `SMTP_USERNAME` / `SMTP_PASSWORD` / `SMTP_FROM` | — | 发信邮箱账号与授权码（未配置时注册发送验证码将返回不可用） |
| `S3_POOL_JSON` | — | 多桶存储池 JSON 数组配置（推荐用于多个 R2 账号池） |
| `S3_ENDPOINT` / `S3_REGION` / `S3_BUCKET` / `S3_ACCESS_KEY_ID` / `S3_SECRET_ACCESS_KEY` | — | `S3_POOL_JSON` 为空时的单桶回退配置 |
| `S3_FORCE_PATH_STYLE` / `S3_DEFAULT_QUOTA_BYTES` | `false` / `10200547328` | 是否启用 Path-Style（MinIO 常需 `true`）及默认桶配额（约 `9.5 GiB`） |
| `MAX_UPLOAD_SIZE_MB` | `100` | 单文件上传大小上限（MB） |
| `DOWNLOAD_URL_TTL_SECONDS` | `60` | 预签名下载链接有效期（秒，限定在 `15~600`） |
| `MCP_ENABLED` | `true` | 是否启用远程 Streamable HTTP MCP 端点 `/api/mcp`（关闭时返回 `503` 并自动引导降级到普通 REST 接口） |
| `TRUSTED_PROXIES` | `127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7` | 允许透传 `X-Forwarded-For` / `X-Real-IP` 的反向代理地址段。容器端口发布在宿主机回环地址上，nginx 回源会以 Docker 网桥网关（如 `172.20.0.1`）出现，**不要只填 `127.0.0.1`**，否则审计日志与限流都会把所有人当成代理 IP |
| `IP_GEO_ENABLED` / `IP_GEO_API_URL` | `true` / `https://ipwho.is/{ip}?lang=zh-CN` | 审计日志 IP 归属地反查开关与接口模板（必须包含 `{ip}`，留空即关闭）。支持 `ipwho.is`、`ip-api.com`、`ipinfo.io`、`ip.useragentinfo.com`、`vore.top` 等常见返回结构 |
| `IP_GEO_TIMEOUT_MS` / `IP_GEO_CACHE_TTL_MINUTES` | `1500` / `1440` | 单次反查超时（毫秒，`200~10000`）与内存缓存有效期（分钟）。反查失败只留空归属地，不影响审计列表 |

> [!NOTE]
> 配置多个 Cloudflare R2 存储桶时，可在 `S3_POOL_JSON` 中填入 JSON 数组，每项包含 `id`、`name`、`endpoint`、`region`、`bucket`、`access_key_id`、`secret_access_key`、`quota_bytes`、`enabled` 等字段。

### 2. 启动 PostgreSQL 与后端服务（Docker Compose）

在仓库根目录执行：

```bash
docker compose up -d --build
```

默认端口映射：
- **PostgreSQL**：`127.0.0.1:25432` -> 容器内 `5432`
- **Backend API**：`0.0.0.0:18086` -> 容器内 `8080`

验证后端健康状态：

```bash
curl http://localhost:18086/api/health
```

> [!TIP]
> 若需要在本地直接调试 Go 后端而不重建后端镜像，可仅启动数据库容器 `docker compose up -d postgres`。由于后端直接通过 `os.Getenv` 读取环境变量，本地运行 `go run ./cmd/server` 前需自行将 `.env` 导入当前 Shell 环境（若需沿用前端 Vite 代理目标，请设置 `APP_PORT=18086`）。

### 3. 启动用户端与管理控制台

用户端和后台管理端在开发模式下均通过 Vite 将 `/api` 代理到 `http://localhost:18086`。

**启动用户端（端口 `5173`）：**

```bash
cd frontend
npm install
npm run dev
```

**启动管理控制台（端口 `5174`）：**

```bash
cd admin
npm install
npm run dev
```

启动后访问：
- 用户端：`http://localhost:5173`
- 管理后台：`http://localhost:5174`（使用 `.env` 中配置的 `ADMIN_EMAIL` 与 `ADMIN_PASSWORD` 登录）

> [!NOTE]
> 独立构建部署前端静态产物时，如接口域名与前端不同源，可通过构建时环境变量 `VITE_API_BASE_URL` 指定后端基础地址，并在后端 `CORS_ALLOW_ORIGINS` 中加入前端访问域名。

---

## 常用开发命令

### M3E 组件与设计令牌
- **同步 `frontend/src/m3` 到 `admin/src/m3`**（修改公共组件后执行）：
  ```bash
  node scripts/sync-m3.mjs
  # 或在 frontend / admin 目录中执行：
  npm run sync:m3
  ```
- **重新生成 M3E 色板与动效令牌**：
  ```bash
  cd frontend
  npm run gen:tokens
  ```

### 类型检查与生产构建

```bash
# 用户端类型检查与构建
cd frontend
npm run type-check
npm run build

# 管理端类型检查与构建
cd admin
npm run type-check
npm run build
```

### 后端单元测试

```bash
cd backend
go test ./...
```

---

## API 概览

所有后端接口统一挂载在 `/api` 前缀下（完整路由定义见 [`backend/internal/router/router.go`](backend/internal/router/router.go)）：

| 分组 | 权限要求 | 主要端点 |
| --- | --- | --- |
| **健康检查** | 公开 | `GET /api/health`（存活）、`GET /api/ready`（数据库就绪）、`GET /api/version` |
| **公开目录** | 公开 | `GET /api/majors`、`GET /api/courses`、`GET /api/materials`、`GET /api/materials/:id` |
| **账号认证** | 公开 | `POST /api/auth/send-code`、`POST /api/auth/register`、`POST /api/auth/login` |
| **登录用户** | 已登录（含禁言） | `GET /api/auth/me`、`PATCH /api/auth/profile`、`GET /api/auth/verification/methods`、`POST /api/auth/verification/edu/send-code`、`POST /api/auth/verification/verify`、`GET /api/my/materials`、`DELETE /api/materials/:id`、`POST /api/materials/:id/download`、`POST /api/materials/:id/report` |
| **资料贡献** | 已认证且未禁言 | `POST /api/majors`、`POST /api/courses`、`POST /api/materials/presign-upload`、`POST /api/materials/:id/confirm` |
| **Agent 临时密钥** | 已登录（上传需已认证且未禁言） | `GET/POST/DELETE /api/auth/agent-key`（全量登录用户可签发）、`GET/POST/DELETE /api/auth/agent-upload-key`（兼容旧版上传密钥端点） |
| **Agent 基础与下载** | `nh_up_…` 临时密钥（含未认证/禁言账号） | `GET /api/agent/me`、`POST /api/agent/materials/:id/download`、`POST /api/agent/materials/:id/preview` |
| **Agent 上传与管理** | 密钥所属账号已认证且未禁言 | `GET /api/agent/uploads/limits`、`GET/POST /api/agent/uploads/collections`、`POST /api/agent/uploads/check-duplicate`、`POST /api/agent/uploads/presign`、`POST /api/agent/uploads/:id/confirm`、`GET /api/agent/uploads/mine`、`PATCH /api/agent/uploads/:id`、`DELETE /api/agent/uploads/:id` |
| **远程 MCP 服务** | 公开检索 + `nh_up_…` 密钥鉴权操作 | `POST/GET/DELETE /api/mcp`（Streamable HTTP；不支持或关闭时降级使用 `/agent.txt` 普通接口） |
| **管理后台** | 管理员（`admin`） | `GET /api/admin/materials`、`DELETE /api/admin/materials/:id`、`POST /api/admin/materials/batch-delete`、`GET /api/admin/reports`、`POST /api/admin/reports/:id/resolve`、`POST /api/admin/reports/batch-resolve`、`GET /api/admin/users`、`PATCH /api/admin/users/:id/verify`、`PATCH /api/admin/users/:id/ban`、`GET/POST /api/admin/buckets`、`PATCH /api/admin/buckets/:id`、`POST /api/admin/buckets/:id/recalculate`、`POST /api/admin/courses/import`、`GET /api/admin/audit-logs`、`GET /api/admin/audit-logs/stats` |

---

## 通过 MCP 与 Agent 接入 NekoHub（搜索 / 下载 / 上传 / 自动降级）

后端内置远程 **Streamable HTTP MCP** 端点（`/api/mcp`），并与个人中心的「Agent 与 MCP 接入」及完整引导文档深度整合：

- **统一临时密钥（`nh_up_…`）**：所有已登录用户均可在个人中心签发 30 分钟有效的临时密钥（免暴露账号密码与登录 JWT），随时可重新生成或撤销。未认证/禁言账号的密钥可用于搜索与下载；已认证且未禁言账号的密钥同时解锁上传与元数据管理闭环。
- **MCP 全能力工具**：支持登录状态管理（`auth_status` / `auth_login` / `auth_logout`）、目录与站内搜索（`list_majors` / `list_courses` / `list_major_collections` / `search_materials` / `get_material` / `get_material_comments` / `get_collection` / `search_dynamics`）、下载与预览（`download_material` / `preview_material`），以及整合原 AI 上传闭环（`get_upload_limits` / `create_major_collection` / `check_duplicate_material` / `presign_upload` / `confirm_upload` / `list_my_materials` / `update_my_material` / `delete_my_material`）。
- **无 MCP 时无缝降级为普通网页接口**：当 Agent 客户端不支持 MCP 或服务端设置 `MCP_ENABLED=false`（`/api/mcp` 返回 `503` 并附带 `fallback_api` 清单）时，Agent 可直接使用同一把 `nh_up_…` 密钥，按 [Agent 接入与降级指南](frontend/public/agent.txt) 与 [上传指南与接口字段](frontend/public/upload.txt) 降级调用 `/api/materials`、`/api/agent/me`、`/api/agent/materials/:id/download` 与 `/api/agent/uploads/*` 等普通网页 REST 接口完成相同流程。

资料上传继续复用 S3/R2 预签名直传：预签名 `PUT` URL 最长有效 15 分钟且绑定声明的精确字节长度，下载链接默认 60 秒有效并独立签发，避免密钥泄露与后端带宽中转。

## 自动化部署（GitHub Actions + 1Panel）

仓库内置 [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml)，在推送到 `main` 分支或手动触发 `workflow_dispatch` 时按变更范围自动执行构建、测试与部署：
- **`deploy-web`**：在 GitHub Runner 构建 `frontend/`（含 `vue-tsc --noEmit` 类型检查），通过 SSH 同步至 `/opt/1panel/www/sites/hrbustnekohub.vodyanitsa.top/index/dist`。
- **`deploy-admin`**：在 GitHub Runner 构建 `admin/`，通过 SSH 同步至 `/opt/1panel/www/sites/hrbustnekohubadmin.fiacloud.top/index/dist`。
- **`deploy-backend`**：在 GitHub Runner 运行 `go test ./...`，使用 Docker Buildx 交叉/原生构建目标服务器架构的后端镜像并压缩传输至服务器，在服务器上通过 `docker load` 与 [`docker-compose.prod.yml`](docker-compose.prod.yml) 启动容器，避免在低配服务器上直接编译导致卡死。

### GitHub Repository Secrets 配置

在 GitHub 仓库 **Settings → Secrets and variables → Actions** 中配置以下 Secrets：

| Secret 名称 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `SERVER_HOST` | 是 | — | 服务器公网 IP 或域名 |
| `SERVER_USER` | 是 | — | SSH 登录用户名（如 `ubuntu`） |
| `SERVER_SSH_KEY` | 是 | — | SSH 私钥全文（对应公钥需在服务器 `~/.ssh/authorized_keys` 中） |
| `SERVER_PORT` | 否 | `22` | 服务器 SSH 端口 |
| `BACKEND_DEPLOY_DIR` | 否 | `/opt/hrbust-nekohub` | 服务器上存放生产 Compose 与 `.env` 的目录 |
| `VITE_API_BASE_URL` | 否 | `""` | 若 1Panel 站点已配置 `/api/` 反代则留空；如使用独立 API 域名可填写基础地址 |

---

## 运维、备份与灾备

生产环境新增了以下能力，完整操作步骤见 [`deploy/runbook.md`](deploy/runbook.md)：

- **探活**：`/api/health` 为存活检查；`/api/ready` 检查数据库连通性，容器健康检查已指向它。
- **R2 异地加密备份**：`scripts/backup-db.sh` 每 6 小时通过 `pg_dump` + AES-256 加密上传到独立 R2 备份桶；`.env`、compose 与 `deploy/` 由 `scripts/backup-config.sh` 加密归档。配置模板见 [`deploy/backup.env.example`](deploy/backup.env.example)，定时任务见 [`deploy/systemd/nekohub-backup.timer`](deploy/systemd/nekohub-backup.timer)。
- **恢复**：`scripts/restore-db.sh --latest --yes` 默认恢复到临时库用于演练；生产覆盖需显式 `ALLOW_PROD_RESTORE=1`。
- **发布快照与回滚**：`scripts/release-preflight.sh`、`release-snapshot.sh`、`release-rollback.sh`、`release-verify.sh` 覆盖发布前备份、镜像/静态站快照、失败回滚与发布后校验，不改变现有 GitHub Actions。
- **安全基线**：生产启动校验 `JWT_SECRET`、数据库密码与 CORS；密码至少 8 位且含字母和数字；普通用户 JWT 72 小时、管理员 12 小时；改密后旧 token 失效；API 带安全响应头与请求体上限；容器非 root、只读根文件系统、`cap_drop: ALL`。
- **反代要求**：1Panel 必须透传 `X-Forwarded-For`（参考 [`deploy/nginx/api-proxy.conf`](deploy/nginx/api-proxy.conf)），否则限流会把所有用户识别为同一个 IP。安全头与静态缓存参考同目录下的 `security-headers.conf` 与 `static-cache.conf`。
- **依赖扫描**：`bash scripts/security-check.sh` 运行 `go vet`、`govulncheck` 与前端 `npm audit`；Dependabot 配置见 [`.github/dependabot.yml`](.github/dependabot.yml)。

> [!NOTE]
> 当前 GitHub Actions 仍只探测 `/api/health`。工作流未在本次改动范围内；下一次可单独改为 `docker compose up -d --wait` + `/api/ready`。

---

## 开源许可

本项目基于 [MIT License](./LICENSE) 开源。
