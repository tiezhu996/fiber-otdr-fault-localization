# BUG_REPRO: 线路查询错误链断链与编辑/基线状态污染

## Bug 是什么

- `internal/repository` 的 `FiberRouteRepository.Get` 丢失 `ErrNotFound` 哨兵：查不到线路时返回普通包装错误，`errors.Is(err, repository.ErrNotFound)` 判定失效，接口 404 被吞成 500。
- `FiberRouteRepository.Update` 的写回 map 只剩 `name` 与 `launch_connector`，`route_status`、`length_m`、`refractive_index` 静默丢字段：编辑线路时这些值改了不落库，读回来还是旧数据。
- `FiberRouteRepository.SetBaseline` 丢失 `WHERE id = ?` 行过滤谓词（也丢了 RowsAffected==0 的 not-found 检查）：给一条线路设基线会把所有线路的 `baseline_trace_id` 一起串写，给不存在的线路设基线也不报错。
- `internal/constants` 的 `eventTypes` map 漏掉 `EventConnector`：复核 connector 事件被判为非法类型。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. `GET /api/v1/routes/999999`：返回 500 INTERNAL_ERROR（应为 404）。
3. `PATCH /api/v1/routes/:id` 把 `route_status`/`length_m`/`refractive_index` 改成新值，再 `GET` 该线路：改动丢失，读回旧值。
4. `POST /api/v1/routes/:id/baseline` 给一条线路设基线，再查另一条线路：两条线路的 `baseline_trace_id` 都被写上了同一个 trace。
5. `PATCH /api/v1/events/:id/review` 提交 `event_type=connector`：返回 400（事件类型不支持）。

## 错误信息

```json
{"error":{"code":"INTERNAL_ERROR","message":"get route failed","request_id":"..."}}
```

编辑字段静默丢失、基线跨线路串写、connector 复核被拒三类问题均稳定复现。
