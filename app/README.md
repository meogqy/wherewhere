# wherewhere Flutter App

iOS + Android 双端客户端，基于 Flutter 3.x。

## 前置条件

- Flutter SDK 3.41+
- 后端 API 已启动（见仓库根目录 README）
- Google Maps API Key（iOS + Android 各配置一处）

## 快速开始

```bash
# 1. 安装依赖
cd app
flutter pub get

# 2. 配置 Google Maps Key
# iOS: app/ios/Runner/Info.plist → GMSApiKey
# Android: app/android/local.properties 添加
#   GOOGLE_MAPS_API_KEY=your_key

# 3. 运行（模拟器）
flutter run

# 指定 API 地址（真机调试时改为局域网 IP）
flutter run --dart-define=API_BASE_URL=http://192.168.1.100:8080
```

## API 地址

| 环境 | 默认地址 |
|------|----------|
| iOS 模拟器 | `http://127.0.0.1:8080` |
| Android 模拟器 | `http://10.0.2.2:8080` |
| 真机 | `--dart-define=API_BASE_URL=...` |

开发环境登录：注册或登录任意邮箱，密码至少 8 位且含字母与数字（如 `password1`）。

## 功能模块

| 模块 | 路径 |
|------|------|
| 登录 / 协议勾选 | `lib/features/auth/` |
| 地图 / 好友列表 | `lib/features/map/` |
| 邀请 / 接受绑定 | `lib/features/friends/` |
| 地理围栏 | `lib/features/geofence/` |
| SOS | `lib/features/sos/` |
| 通知 | `lib/features/notifications/` |
| 会员 | `lib/features/subscription/` |
| 设置 / 注销 | `lib/features/settings/` |

## 深度链接

邀请链接格式：`wherewhere://invite?code=XXXXXX`

## 与旧工程的关系

早期 SwiftUI 原型（`ios/`）与独立 PoC（`ios-poc/`）已删除，统一使用本目录。

## 待接入

- [x] StoreKit / Google Play 内购（见 [docs/InAppPurchase.md](../docs/InAppPurchase.md)）
- [x] FCM / APNs 推送（需 Firebase + 后端密钥，见 [docs/FirebaseSetup.md](../docs/FirebaseSetup.md)）
- [x] API 缺口：删好友、编辑围栏、通知已读、SOS 取消、设置页刷新资料
- [ ] 后台定位省电档位 UI
