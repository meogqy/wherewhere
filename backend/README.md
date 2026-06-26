# Backend API

Go + Gin + PostgreSQL + Redis.

## Quick start

```bash
# from repo root
docker compose up -d
cp .env.example .env

cd backend
go mod tidy
go run ./cmd/api
```

API: http://localhost:8080

## Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | — | Health check (includes postgres/redis) |
| POST | `/v1/auth/register` | — | Register `{email, password, nickname?}` |
| POST | `/v1/auth/login` | — | Login `{email, password}` |
| GET | `/v1/me` | JWT | Current user |
| POST | `/v1/locations/batch` | JWT | Upload location batch |
| GET | `/v1/friends/:id/location` | JWT | Friend snapshot (需好友关系) |
| POST | `/v1/friends/invites` | JWT | 创建邀请码 |
| GET | `/v1/friends/invites/:code` | JWT | 预览邀请 |
| POST | `/v1/friends/invites/accept` | JWT | 接受绑定 `{invite_code, consent}` |
| GET | `/v1/friends` | JWT | 好友列表（含位置 snapshot） |
| POST | `/v1/friends/pause` | JWT | 暂停共享 `{duration_hours?}` |
| POST | `/v1/friends/resume` | JWT | 恢复共享 |
| DELETE | `/v1/friends/:id` | JWT | 解除绑定 |
| GET | `/v1/geofences` | JWT | 围栏列表 |
| POST | `/v1/geofences` | JWT | 创建围栏（免费 1 个） |
| PATCH | `/v1/geofences/:id` | JWT | 更新围栏 |
| DELETE | `/v1/geofences/:id` | JWT | 删除围栏 |
| GET | `/v1/notifications` | JWT | 通知列表 |
| POST | `/v1/notifications/:id/read` | JWT | 标记已读 |
| POST | `/v1/sos` | JWT | 触发 SOS |
| POST | `/v1/sos/:id/resolve` | JWT | 取消 SOS |
| POST | `/v1/devices/register` | JWT | 注册推送 Token |
| GET | `/v1/subscription` | JWT | 会员权益 |
| POST | `/v1/subscription/verify` | JWT | iOS JWS or Android purchase_token |
| GET | `/legal/*` | — | 隐私政策等静态页 |
| POST | `/v1/poc/locations/batch` | X-POC-Token | PoC upload |
| GET | `/v1/poc/snapshot` | X-POC-Token | PoC latest point |

## 好友绑定演示

```bash
make demo-friends   # 需 API 运行中
```

或手动：

```bash
# A 注册
curl -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@demo.local","password":"password1","nickname":"Alice"}'

# A 创建邀请（替换 TOKEN_A）
curl -X POST http://localhost:8080/v1/friends/invites \
  -H "Authorization: Bearer TOKEN_A"

# B 注册并接受（替换 TOKEN_B、CODE）
curl -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"bob@demo.local","password":"password1","nickname":"Bob"}'

curl -X POST http://localhost:8080/v1/friends/invites/accept \
  -H "Authorization: Bearer TOKEN_B" \
  -H "Content-Type: application/json" \
  -d '{"invite_code":"ABC123","consent":true}'
```

## 会员权益

| 权益 | 免费 | 会员 |
|------|------|------|
| 好友数 | 1 | 5 |
| 围栏 | 1 | 无限 |

位置数据仅写入 Redis 最新快照（约 24h TTL），不存储历史轨迹。

开发环境可 `POST /v1/subscription/verify` + `{"dev": true}` 模拟开通（非 production）。

## 法律文档

启动 API 后访问：

- http://localhost:8080/legal/privacy.html
- http://localhost:8080/legal/terms.html
- http://localhost:8080/legal/location-consent.html
- http://localhost:8080/legal/subscription.html

## 推送（APNs + FCM）

围栏 / SOS 触发时会写入应用内通知，并尝试远程推送：

| 平台 | 环境变量 |
|------|----------|
| iOS | `APNS_KEY_PATH`, `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_TOPIC`, `APNS_PRODUCTION` |
| Android | `FCM_CREDENTIALS_PATH`（Firebase 服务账号 JSON 路径） |

客户端登录后调用 `POST /v1/devices/register`：

```json
{ "platform": "ios|android", "push_token": "...", "app_version": "1.0.0" }
```

详见 [docs/FirebaseSetup.md](../docs/FirebaseSetup.md)。

## 测试

```bash
go test ./...
```

## 业务规则

- 免费用户最多 **1** 位 active 好友（`FRIEND_LIMIT`）
- 绑定需被邀请方 `consent: true`
- 暂停共享后，对方 API 返回 `is_sharing: false`
