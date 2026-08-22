# gb-522 真实执行与验收记录

## 1. 基本信息

- 项目：`gb-522 / fiber-otdr-fault-localization`
- 验证日期：`2026-08-22`（Asia/Shanghai）
- 完整验证窗口：`01:23-01:49 CST`
- 项目路径：`/Users/gaobo/repositories/gitlab/评审项目/0-1代码生成提示词/golang-改编提示词/2000档项目提示词-20260821-第二批/gb-522`
- 实现提交：`951d7bccf149260708abc1ff823bd97a3eef3c3f`
- Compose 启动：`docker compose up -d --build`
- 端口：前端 `18522`，后端 `19522`，PostgreSQL `57522`，runtime smoke `20522`

## 2. 构建、静态检查与自包含启动

| 检查 | 实际结果 |
| --- | --- |
| `go work sync` | 通过 |
| `go build ./backend/...` | 通过 |
| `go vet ./backend/...` | 通过 |
| `go test ./backend/...` | 通过；算法表驱动测试与固定 JSON 夹具通过 |
| `npm --prefix frontend ci` | 通过；依赖锁定可重现 |
| `npm --prefix frontend run build` | 通过；`vue-tsc --noEmit` 与 Vite 8.2.2 生产构建成功 |
| `npm audit --registry=https://registry.npmjs.org` | `found 0 vulnerabilities` |
| `project_scale.py .` | `Go 功能代码 2815 行 / 42 个 .go 文件`，位于 2500-4200 行/24-42 文件红线内 |
| `runtime_smoke.py .` | 通过；`go run ./cmd/server`，SQLite 内存库，`http://127.0.0.1:20522/healthz` 返回 HTTP 200 |
| `docker compose config --quiet` | 通过 |

## 3. Compose 与数据库验证

`docker compose up -d --build` 后的实测状态：

| 服务 | 映射 | 状态 |
| --- | --- | --- |
| `postgres` | `57522 -> 5432` | `Up (healthy)` |
| `backend` | `19522 -> 8080` | `Up (healthy)` |
| `frontend` | `18522 -> 80` | `Up (healthy)` |

健康链路实测：

- `GET http://127.0.0.1:19522/healthz` -> 200
- `GET http://127.0.0.1:19522/readyz` -> 200
- `GET http://127.0.0.1:18522/api/healthz` -> 200
- `POST http://127.0.0.1:18522/api/v1/auth/login` -> 200
- backend/frontend 最后 250 行日志的 panic、5xx 与 error 扫描为空。
- PostgreSQL `pg_constraint` 实际存在 `algorithm_event_type_allowed`、`event_type_allowed`、`case_status_allowed`、`route_status_allowed`、`user_role_allowed`。
- `.dockerignore` 生效后，前端 Docker 上下文从首轮约 205 MB 收缩为最终约 143 KB。

## 4. API 冒烟

API 验收于 `2026-08-22` CST 的同一 Compose 会话分 A/B 两批执行。请求体均由 `jq` 生成，原始采样包含 240 个点。

| 批次 | 方法与路径 | 预期 | 实际 | 断言 |
| --- | --- | --- | --- | --- |
| A | `GET /api/v1/routes` | 401 | 401 | 无 Bearer token 被 `AUTH_REQUIRED` 拒绝 |
| A | `POST /api/v1/auth/login` (analyst) | 200 | 200 | 返回 analyst JWT 与用户角色 |
| A | `POST /api/v1/auth/login` (reviewer) | 200 | 200 | 返回 reviewer JWT 与用户角色 |
| A | `POST /api/v1/routes` | 201 | 201 | 创建 `GB522A01`，长度/折射率通过后端校验 |
| A | `POST /api/v1/traces/import` | 201 | 201 | 导入基线轨迹 #1，保留原始点与处理参数 |
| A | `POST /api/v1/traces/import` | 201 | 201 | 导入当前轨迹 #2 |
| A | `POST /api/v1/routes/1/baseline` (analyst) | 403 | 403 | RBAC 拒绝 analyst 设置基线 |
| B | `POST /api/v1/routes/1/baseline` (reviewer) | 200 | 200 | 基线设为 trace #1 |
| A | `POST /api/v1/traces/1/detect` | 200 | 200 | 基线轨迹确定性检出 2 个事件 |
| A | `POST /api/v1/traces/2/detect` | 200 | 200 | 当前轨迹确定性检出 3 个事件 |
| A | `GET /api/v1/events?trace_id=2` | 200 | 200 | 返回 3 个真实数据库事件 |
| B | `PATCH /api/v1/events/3/review` | 200 | 200 | 人工修订为 `break`，`reviewed=true`，算法原值保留 |
| B | `POST /api/v1/cases` | 201 | 201 | 建立 case #1，初始 `draft/version=1` |
| B | `POST /api/v1/cases/1/analyze` | 200 | 200 | 完成基线匹配，进入 `pending_review/version=3` |
| B | `POST /api/v1/cases/1/confirm` (analyst) | 403 | 403 | 只有 reviewer/admin 能确认 |
| B | `POST /api/v1/cases/1/confirm` (reviewer) | 200 | 200 | 进入 `confirmed/version=4`，保存人工结论 |
| B | `POST /api/v1/cases/1/confirm` (stale version) | 409 | 409 | 重复/过期版本被 `STATE_CONFLICT` 拒绝 |
| B | `POST /api/v1/cases/1/close` | 200 | 200 | 进入 `closed/version=5` |
| B | `POST /api/v1/cases/1/analyze` (closed) | 409 | 409 | 关闭后不可修改 |
| B | `GET /api/v1/audit?route_id=1` | 200 | 200 | 返回 12 条不可变审计记录 |

最终安全升级镜像另于 `2026-08-22T01:46:58+0800` 通过真实 API 生成 `FINALGB522` 线路、trace #1（240 点）并检出 3 个事件，供最终 Browser 回归。

## 5. Codex 内置 Browser 验收

全程只使用 Codex 内置 Browser，未使用外部 Chrome、Chrome 扩展、Computer Use 或独立 Playwright。

| 步骤 | 实际结果 |
| --- | --- |
| reviewer 登录 | `reviewer / DemoPass123!` 登录成功，进入复核台 |
| `/routes` | 展示真实 `GB522A01` 线路、光学参数、基线轨迹与历史轨迹 |
| `/traces` | trace #1/#2 真实 API 曲线正常，轨迹、噪声底和 3 个事件可见 |
| 轨迹缩放 | 点击“放大轨迹”后视窗变更，截图可见缩放后曲线 |
| `/events` | 打开 pending 事件，提交“内置浏览器验收…”复核备注，列表刷新为“重新复核” |
| `/cases` | 已关闭 case #1 的对比轨迹、估算位置、不确定度和人工结论正常 |
| `/audit` | 显示 13 条记录，可见新增事件复核记录与 request ID |
| 退出 | 点击退出后立即回到登录页 |
| Console | `rootTab.dev.logs() = []`，无 console error |

最终 ECharts 6.1/Vite 8.2 镜像回归：

- analyst 登录后 `/traces` 显示 `FINALGB522`、trace #1、240 采样点和 3 个事件。
- 页面实际存在 1 个 canvas，截图可见完整非空衰减曲线与三处事件标记。
- 点击放大前后 full-page 截图 SHA256 从 `06c6...560c` 变为 `0ab3...a572`，证明交互生效。
- `dev.logs() = []`。

截图：

- `output/root-browser-trace.jpg`（原始轨迹，2026-08-22 01:34:01 CST）
- `output/root-browser-trace-zoom.jpg`（放大后轨迹，2026-08-22 01:34:12 CST）
- `output/root-browser-event-reviewed.jpg`（事件复核后，2026-08-22 01:35:18 CST）
- `output/root-browser-final-trace.jpg`（最终依赖镜像曲线，2026-08-22 01:48:04 CST）

## 6. 提示词覆盖结论

- `FiberRoute`、`TraceCapture`、`EventMarker`、`LocalizationCase` 贯穿 PostgreSQL、model/dto/repository/service/handler/router 和前端 type/api/store/page。
- 移动中值去噪、尾部噪声底中位数、一阶差分峰值、连续峰合并、样本距离换算与越界拒绝均为纯 Go 确定性实现。
- 基线比对实际输出新增、消失、损耗增大差异；算法原值与人工复核值分字段保存。
- JWT/RBAC 同时贯穿后端中间件/路由/服务和前端守卫/按钮，401/403 已真实验证。
- `TraceChart`、`EventTypeBadge`、`ReviewDialog`、`useAuth`、`useTraceViewport` 在指定页面复用。
- request ID、结构化日志、不可变审计、统一错误码、三类限流和优雅停机已实现。日志不记录 JWT、密码或完整采样数组。
- README 包含 Docker 优先启动、账号、功能、技术栈、目录、变量、API、枚举出现位置、算法公式/限制、安全边界、开发命令、排错与 License。
- 未发现功能性偏离；系统不连接设备、不自动派工或切换链路，定位结果始终需人工复核。

## 7. 停服与清理

两次验收会话结束均执行：

```bash
docker compose down -v --remove-orphans
docker compose ps
```

最终结果：本项目 frontend/backend/postgres 容器、Compose 网络和 PostgreSQL 命名卷已删除，`docker compose ps` 只有表头、无残留服务；未停止或删除其他项目资源。

## 8. 企业级复审补充（2026-08-22）

### 修复项

- 修复案例页面误把新建表单阈值发送给已有案例的问题；已有案例分析现在发送空参数，由后端读取案例创建时持久化的 `distance_tolerance_m / loss_increase_db`。
- 增加 `analyzing` 租约回收：超过 10 分钟未更新的中断分析在下一次分析请求中以条件更新回到 `draft`，恢复状态与审计事件在同一事务中写入，并递增版本，避免进程崩溃留下永久中间态。
- 增加线路档案编辑闭环：抽屉内可编辑名称、长度、折射率、连接器和状态，调用真实 `PATCH /api/v1/routes/:id`；修复线路更新审计的 before/after 别名覆盖，使前值可追溯。
- 审计快照递归脱敏 `password/passwd/token/authorization/secret/credential/private_key/api_key` 等键；认证请求每次以数据库当前 active 用户和 role 为准，不信任过期 JWT 角色声明。

### 自动化与真实验证

- `go test ./...`：通过，包含嵌套审计脱敏和过期分析租约回收测试。
- `go vet ./...`、`go test -race ./...`：通过。
- `npm run build`：通过（`vue-tsc --noEmit && vite build`）；项目没有独立 `test` npm script，已如实记录。
- `npm audit --registry=https://registry.npmjs.org --omit=dev`：0 vulnerabilities。
- `docker compose up -d --build`：PostgreSQL、backend、frontend 均 healthy。
- 真实 API：创建 `ENT522B` 后 PATCH 为 `Enterprise Fiber B Revised / maintenance` 返回 200；reviewer 查询审计时 before 为 `Enterprise Fiber B / active`、after 为 `Enterprise Fiber B Revised / maintenance`，确认前值未被覆盖。
- Codex 内置 Browser：analyst 登录成功；`/routes` 真实线路列表、查看抽屉和“编辑档案”对话框可见；`/cases` 空状态和状态轨道可见；390px、320px 均显示品牌、导航和线路页，无页面阻断；`tab522.dev.logs()` 返回 `[]`。
- 截图：`output/enterprise-routes-edit.jpg`、`output/enterprise-mobile-390.jpg`、`output/enterprise-mobile-320.jpg`。

### 停服

复审完成执行 `docker compose down -v --remove-orphans`；随后 `docker compose ps` 无服务，未触碰其他项目资源。
