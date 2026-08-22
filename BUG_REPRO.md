# BUG_REPRO: 案例状态机跨包错位

## Bug 是什么

- `internal/constants` 的案例状态转换表新增了复核中间态 `reviewing`，但转换表只配了 `pending_review -> reviewing -> draft`，缺了 `reviewing -> confirmed` 这条边；`CanTransition(reviewing, confirmed)` 返回 false，复核中的案例无法进入已确认。
- `CaseStatus.Valid()` 是硬编码列表，漏掉了 `reviewing`，导致复核中间态被判为非法状态。
- `internal/model` 的 `LocalizationCase.IsReviewing()` 写回判定用的是 `pending_review` 而不是 `reviewing`，状态识别错位。
- `internal/handler` 的案例列表 `List` 忽略 `status` 过滤参数，按状态查询时返回全部案例，统计口径错乱。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. 新建案例并执行分析进入 `pending_review`，再进入 `reviewing`。
3. 尝试把复核中的案例确认到 `confirmed`：`CanTransition(CaseReviewing, CaseConfirmed)` 返回 false，确认被状态机拒绝。
4. `GET /api/v1/cases?status=draft` 返回所有状态的案例（过滤失效）。

## 错误信息

确认复核案例时返回：

```json
{"error":{"code":"STATE_CONFLICT","message":"case is not pending review or its version changed","request_id":"..."}}
```

列表接口未按 `status=draft` 过滤，返回混入其它状态的案例。
