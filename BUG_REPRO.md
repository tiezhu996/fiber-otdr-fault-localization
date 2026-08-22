# BUG_REPRO: 缺失轨迹/线路被误判成 500

## Bug 是什么

- `internal/repository` 的轨迹仓储 `Get` 在记录不存在时不再返回 `ErrNotFound` 哨兵，改用 `%v` 包装原始错误，`errors.Is(err, repository.ErrNotFound)` 永远为 false。
- 服务层 `Get` / `Import` 因此把「资源不存在」误判成内部错误，返回 500 而不是 404；`UpdateProcessing` 同样丢失哨兵。
- `internal/handler` 的轨迹 `Get` handler 又把任何服务错误硬编码成 500 JSON 响应，404 无法透出。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. `GET /api/v1/traces/9999`（不存在的轨迹 id）→ 应返回 404，实际返回 500。
3. `POST /api/v1/traces/import` 携带不存在的 `route_id` → 应返回 404，实际返回 500。

## 错误信息

```json
{"error":{"code":"INTERNAL_ERROR","message":"get trace failed","request_id":"..."}}
```

本应返回：

```json
{"error":{"code":"NOT_FOUND","message":"trace does not exist","request_id":"..."}}
```
