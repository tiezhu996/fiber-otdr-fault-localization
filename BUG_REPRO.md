# BUG_REPRO: 登录错误链断链级联

## Bug 是什么

- `internal/service` 的 `AuthService.Login` 把「账号不存在」和「密码错误」都包成 `internal(...)`（CodeInternal/500）：账号不存在时没有用 `errors.Is(err, repository.ErrNotFound)` 区分未授权与真实数据库故障；密码比对失败也直接当内部错误处理。
- `AuthService.Parse` 令牌解析时，账号记录查不到同样映射成 `CodeInternal/500`（account lookup failed），而不是未授权。
- `internal/handler` 的 `AuthHandler.Login` 不调用同文件的 `fail(c, err)`，而是把登录失败硬编码成 `500 INTERNAL_ERROR + "login failed"`，把 service 层已含糊的错误码/消息再抹掉一层。

## 如何触发

1. 启动后端：`cd backend && go run ./cmd/server`（SQLite 内存库即可）。
2. `POST /api/v1/auth/login` 用不存在的用户名（如 ghost-user）：返回 500 INTERNAL_ERROR。
3. `POST /api/v1/auth/login` 用已存在用户 analyst + 错误密码：同样返回 500 INTERNAL_ERROR。
4. 用不存在的 user_id 签发并解析令牌：`Parse` 返回 500（account lookup failed）。

## 错误信息

三种认证失败统一返回：

```json
{"error":{"code":"INTERNAL_ERROR","message":"login failed","request_id":"..."}}
```

无法区分「账号不存在 / 密码错 / 账号失效」，错误链也判不出未授权类型。
