# BUG_REPRO: 限流器并发竞态与作用域共享

## Bug 是什么

- `internal/middleware.RateLimiter` 的 `visitors` map 在请求扣减路径（`Allow`）与后台清理路径（`SweepExpired`）都没有加锁，并发请求会触发 data race，偶发 `mapdelete_fast64`/`mapaccess2_faststr` 竞态，额度计数错乱（没到上限就 429、超了还放行）。
- `SweepExpired` 的清理谓词写反：把仍有效的 bucket 删除、把已过期的 bucket 留下，活跃额度被误清。
- `Snapshot` 直接返回内部 map 引用，调用方可并发改写内部状态。
- `cmd/server/main.go` 的 `newLimiters` 让登录/导入/分析三个作用域共用一个限流器实例，登录额度会挤占导入与分析额度。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可，见 `runtime_smoke.json`）。
2. 并发压测登录接口 `POST /api/v1/auth/login`（如 `go test -race` 下多 goroutine 同时调用 `RateLimiter.Allow` 与 `SweepExpired`）。
3. 观察额度失真、429 提前或竞态报告；登录额度耗尽后，轨迹导入/分析接口也会被误限流。

## 错误信息

```
WARNING: DATA RACE
Read at 0x00c00065cd50 by goroutine 33:
  runtime.mapdelete_fast64()
      /opt/homebrew/Cellar/go/1.25.1/libexec/src/internal/runtime/maps/runtime_fast64_swiss.go:502 +0x8c
  fiber-otdr-fault-localization/backend/internal/middleware.(*RateLimiter).Allow()
      .../backend/internal/middleware/middleware.go:104 +0x6c
  fiber-otdr-fault-localization/backend/internal/router.Register.RateLimitMiddleware.func1()
      .../backend/internal/middleware/middleware.go:138 +0x98

Previous write at 0x00c00065cd50 by goroutine 31:
  runtime.mapaccess2_faststr()
      /opt/homebrew/Cellar/go/1.25.1/libexec/src/internal/runtime/maps/runtime_faststr_swiss.go:162 +0x29c
  fiber-otdr-fault-localization/backend/internal/middleware.(*RateLimiter).Allow()
      .../backend/internal/middleware/middleware.go:112 +0x1bc
```

限流被误触发时响应：

```json
{"error":{"code":"RATE_LIMITED","message":"request rate limit exceeded","request_id":"..."}}
```
