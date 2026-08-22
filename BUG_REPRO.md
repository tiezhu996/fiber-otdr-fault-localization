# BUG_REPRO: readyz 上下文污染与就绪误报

## Bug 是什么

- `internal/service.AuditService` 把首个就绪检查请求的 context 存进结构体字段 `readyCtx` 并一直复用：第一个请求带短 deadline 超时后，后续所有 `/readyz` 探测都用同一个已过期上下文，`context deadline exceeded` 反复报错。
- `internal/handler.AuditHandler.Ready` 丢弃请求上下文，改用 `context.Background()`，且忽略 `Ready` 返回的错误——请求取消或数据库不可用时仍返回 200「ready」。
- `internal/repository.Store.Ping` 用 `sqlDB.Ping()` 而非 `PingContext(ctx)`，调用方传入的取消/超时语义被彻底丢弃。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. 用带 5ms deadline 的 context 调用一次 `AuditService.Ready`，等 deadline 过期后再用 `context.Background()` 调用 `Ready` → 第二次也报 `context deadline exceeded`（应正常通过）。
3. 请求带已取消 context 访问 `GET /readyz` → 返回 200（应返回 503）；把数据库连接池关掉后访问 `GET /readyz` → 仍返回 200（应返回 503）。

## 错误信息

```
database readiness ping: context deadline exceeded
```

正常应返回：

```json
{"status":"not_ready"}
```
