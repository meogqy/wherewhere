# TestFlight 与 App Store 上架指南

## 前置条件

- [ ] Apple Developer Program（$99/年）
- [ ] App Store Connect 中创建 App（Bundle ID: `app.wherewhere.ios`）
- [ ] 隐私政策 URL 可访问（本地：`http://localhost:8080/legal/privacy.html`，生产需 HTTPS）
- [ ] 演示账号 A/B 已绑定

## 1. 配置签名

1. Xcode → 打开 `app/ios/Runner.xcworkspace` → Target **Runner** → Signing & Capabilities  
2. 选择 Team，开启 **Automatically manage signing**  
3. 确认 Capabilities：**Background Modes → Location updates**、**Push Notifications**

## 2. APNs 密钥（推送）

1. [Apple Developer](https://developer.apple.com) → Keys → 创建 APNs Key  
2. 下载 `.p8`，配置后端环境变量：

```bash
APNS_KEY_PATH=/path/to/AuthKey_XXXX.p8
APNS_KEY_ID=XXXXXXXXXX
APNS_TEAM_ID=XXXXXXXXXX
APNS_TOPIC=app.wherewhere.ios
APNS_PRODUCTION=false   # TestFlight 先用 sandbox，上架后改 true
```

3. 重启 API，iOS 登录后自动上报 push token

## 3. Archive 并上传

```bash
cd app
flutter build ipa --release
# 或使用 Xcode 打开 app/ios/Runner.xcworkspace 进行 Archive
open ios/Runner.xcworkspace
```

Xcode 菜单：**Product → Archive** → **Distribute App** → **App Store Connect** → Upload

或使用命令行：

```bash
cd app
flutter build ipa --export-options-plist=ios/ExportOptions.plist
```

## 4. TestFlight 内测

1. App Store Connect → TestFlight → 等待处理完成（约 10–30 分钟）  
2. 添加内部测试员（团队成员）或外部测试组  
3. 填写「测试信息」与出口合规（加密：通常选「否」或标准 HTTPS）

## 5. App Store 审核材料

| 项 | 内容 |
|----|------|
| 审核备注 | 提供两个测试手机号；说明登录验证码在开发环境为 123456，生产为短信 |
| 演示视频 | 建议录制：登录 → 邀请绑定 → 地图看位置 → 围栏 → SOS |
| 隐私 URL | `https://your-domain/legal/privacy.html` |
| 年龄分级 | 建议 12+ |

## 6. 订阅配置（StoreKit）

1. App Store Connect → 订阅 → 创建订阅组 `wherewhere_plus`  
2. 添加产品 ID（与 Flutter 内购配置一致）：
   - `app.wherewhere.ios.monthly`
   - `app.wherewhere.ios.yearly`
3. 配置价格（参考 PRD：月 ¥28、年 ¥158）

## 7. 生产检查清单

- [ ] `JWT_SECRET` 已更换  
- [ ] `APP_ENV=production`  
- [ ] `ALLOW_DEV_SUBSCRIPTION` 未设置或为 false  
- [ ] 短信服务已接入（替换 dev 固定验证码）  
- [ ] HTTPS + 域名  
- [ ] 数据库备份策略  

## 8. 常见问题

**审核拒批后台定位**：在 Review Notes 说明用途，附演示账号与视频。

**推送收不到**：确认 token 已注册（`POST /v1/devices/register`）、APNs 环境（sandbox vs production）与证书一致。

**验证码**：生产环境必须接入真实短信，移除 `dev_code` 返回。
