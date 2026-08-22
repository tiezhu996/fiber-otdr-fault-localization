# BUG_REPRO: 案例分析并发租约生命周期错位

## Bug 是什么

- `internal/repository` 的案例仓储三个条件更新都丢了关键谓词：
  - `Transition` 不再校验 `version` 与期望状态，同一版本的两个并发迁移都能成功，出现「双赢家」，结果互相覆盖；
  - `SaveAnalysis` 不再校验 `case_status = analyzing`，非分析状态的案例也能被写入分析结果；
  - `RecoverStaleAnalysis` 不再校验 `updated_at < cutoff`，新鲜运行的租约会被过期回收误重置回草稿。
- `internal/service` 的分析流程在过期回收成功后不重新加载案例，继续拿内存里的旧状态走迁移判断，导致状态冲突。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. 两个请求同时 `POST /api/v1/cases/:id/analyze` 同一个草稿案例：两个都可能成功进入分析，结果互相覆盖。
3. 对一个刚进入 `analyzing` 的案例调用过期回收：新鲜租约被重置回 `draft`。
4. 对非 `analyzing` 状态案例调用分析保存：仍被写入 `pending_review`。

## 错误信息

并发分析时两个请求都返回成功，但最终 `differences_json` 只保留其中一个结果；或过期回收把正在跑的分析重置，返回：

```json
{"error":{"code":"STATE_CONFLICT","message":"case must be in draft before analysis","request_id":"..."}}
```
