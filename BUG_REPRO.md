# BUG_REPRO: 线路部分更新空指针崩溃

## Bug 是什么

- `internal/service` 的线路更新方法 `Update` 对可选字段指针未判空直接解引用：PATCH 只带部分字段（如只改 name）时，`*request.LengthM`、`*request.RefractiveIndex`、`*request.RouteStatus` 等 nil 指针被解引用，触发 `runtime error: invalid memory address or nil pointer dereference`，接口返回 500，前端白屏。
- `internal/handler` 的线路 `Create` / `Update` handler 跳过了入参绑定校验，空请求体或非法 JSON 也会直接透传进服务层，同样触发空指针或产生空数据。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. `PATCH /api/v1/routes/:id` 只带部分字段，例如 `{"name":"新名字"}` → 服务层解引用 nil 指针，返回 500。
3. `POST /api/v1/routes` 发送空请求体 → 校验被跳过，创建出空字段线路或返回 500。

## 错误信息

```
panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x2 addr=0x0 pc=0x10060f7ac]

goroutine 7 [running]:
fiber-otdr-fault-localization/backend/internal/service.(*RouteService).Update()
	.../backend/internal/service/route_service.go:80 +0x28c
```

接口响应：

```json
{"error":{"code":"INTERNAL_ERROR","message":"unexpected server error","request_id":"..."}}
```
