# wherewhere

授权共享位置，让在意的人时刻安心。

亲友 / 情侣实时位置共享与安全守护 App（立项中），对标 [时刻守护](https://apps.apple.com/cn/app/id1451287165) 等竞品，差异化聚焦 **实时刷新**、**隐私透明**、**省电可控**。

---

## 快速开始

```bash
# 1. 启动数据库
docker compose up -d

# 2. 环境变量
cp .env.example .env

# 3. 启动 API
cd backend
go mod tidy
go run ./cmd/api

# 4. 启动 Flutter App
cd app
flutter pub get
flutter run
```

验证：

```bash
curl http://localhost:8080/health
```

详见 [backend/README.md](./backend/README.md)。

---

## 仓库结构

```
wherewhere/
├── 竞品.md              # 竞品分析
├── PRD.md               # 产品需求
├── 架构设计.md           # 技术架构
├── UI设计说明.md         # 交互与视觉
├── 合规清单.md           # 上架与隐私合规
├── M0-定位PoC.md         # 后台定位验证方案
├── docker-compose.yml   # PostgreSQL + Redis
├── backend/             # Go API 服务
└── app/                 # Flutter 客户端（iOS + Android）
    ├── lib/
    ├── ios/             # Flutter 生成的 iOS 工程
    └── android/         # Flutter 生成的 Android 工程
```

---

## 文档索引

| 文档 | 说明 |
|------|------|
| [竞品.md](./竞品.md) | 时刻守护及 Lookus、Mua、心动日常等竞品分析 |
| [PRD.md](./PRD.md) | 产品需求文档（MVP → v1.0） |
| [架构设计.md](./架构设计.md) | 技术架构、数据库、API、客户端模块 |
| [UI设计说明.md](./UI设计说明.md) | 视觉方向、线框、组件规范 |
| [合规清单.md](./合规清单.md) | App Store / PIPL 合规与上架 Checklist |
| [M0-定位PoC.md](./M0-定位PoC.md) | 后台定位 PoC 测试方案 |
| [backend/README.md](./backend/README.md) | API 接口与本地开发 |
| [app/README.md](./app/README.md) | Flutter 双端工程与运行 |
| [docs/TestFlight.md](./docs/TestFlight.md) | TestFlight 与上架指南 |
| [docs/FirebaseSetup.md](./docs/FirebaseSetup.md) | Firebase / 推送配置 |

---

## 产品摘要

| 项 | 内容 |
|----|------|
| 目标用户 | 情侣、异地伴侣、年轻家长 |
| MVP 平台 | iOS + Android（Flutter） |
| 核心功能 | 双向绑定、实时地图、地理围栏、SOS、暂停共享 |
| v1.0 | + 订阅内购、IM |

---

## 技术栈

| 层 | 选型 |
|----|------|
| 客户端 | **Flutter**（iOS + Android 一套代码） |
| 地图 | Google Maps Flutter |
| 后端 | Go + Gin + PostgreSQL + Redis |
| 推送 | APNs + FCM（待接入 Flutter） |

---

## 路线图

| 阶段 | 目标 | 状态 |
|------|------|------|
| 文档 | 竞品、PRD、架构、UI、合规 | ✅ |
| M0 | 后台定位 PoC、耗电基准 | 🔄 可用 `app/` + 后端 PoC API 真机验证 |
| MVP | iOS + Android TestFlight / 内测 | 🔄 Flutter 双端核心功能已 scaffold |
| v1.0 | 上架 + 内购校验 | 待开始 |

---

## 修订

| 日期 | 说明 |
|------|------|
| 2026-06-17 | 初始化文档 |
| 2026-06-17 | 后端骨架、docker-compose、合规、PoC、ios-poc 源码 |
| 2026-06-17 | 好友绑定 API + iOS App 工程（XcodeGen） |
| 2026-06-17 | 围栏/SOS + 订阅权益 + APNs + 法律页 + TestFlight 文档 |
| 2026-06-17 | 移除轨迹功能；位置仅 Redis 实时快照，不持久化历史 GPS |
| 2026-06-17 | 客户端迁移至 Flutter（app/），iOS+Android 双端 |
| 2026-06-17 | Phase 4 API 缺口：删好友、编辑围栏、通知已读、SOS 取消、GET /me |
| 2026-06-17 | Phase 3 内购：StoreKit 2 + Google Play 校验，Flutter 购买/恢复 |
