# BUG_REPRO: 差异列表 ID 串场与复核链路校验/过滤缺失

## Bug 是什么

- `internal/algorithm` 的 `CompareBaseline` 把 `id` 声明提升到循环外：消失事件的 `BaselineEventID` 与新增事件的 `CurrentEventID` 都指向同一个 `&id` 变量，所有差异的 ID 在循环结束后全部等于最后一个事件的 ID，差异列表内容串场。
- `internal/dto` 的 `ReviewEventRequest` 删掉了 `distance_m` 的 `gte=0` 与 `review_note` 的 `min=3` 校验：复核时可提交负数距离和过短备注，直接落库。
- `internal/handler` 的 `EventHandler.List` 整段删掉了 `reviewed` 查询参数解析：`?reviewed=true` 过滤不再生效，列表混入未复核事件。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. 用两条各有事件的轨迹做基线比对：消失/新增差异的 `baseline_event_id`/`current_event_id` 全部变成同一个值。
3. `GET /api/v1/events?reviewed=true`：返回的列表包含未复核事件。
4. `PATCH /api/v1/events/:id/review` 提交 `distance_m=-5` 或 `review_note="ab"`：返回 200 并落库（应为 400）。

## 错误信息

差异列表 JSON 中多个差异的 ID 相同；已复核筛选返回未复核事件；复核接口对非法输入返回成功。
