# M0 后台定位 PoC 方案

> 版本：v0.1 · 2026-06-17  
> 目标：验证 iOS 后台定位可行性、耗电基准、上报链路，为 MVP 选型提供数据  
> 周期：约 2 周

---

## 1. PoC 目标

| # | 问题 | 成功标准 |
|---|------|----------|
| Q1 | 平衡档后台定位能否稳定上报？ | 8h 后台 ≥90% 点位按时到达服务端 |
| Q2 | 24h 额外耗电多少？ | 平衡档 < 8%；省电档 < 5% |
| Q3 | silent push 能否唤醒补报？ | 唤醒后 60s 内上报成功 ≥80% |
| Q4 | 轨迹简化是否可接受？ | 10km 行程简化后视觉偏差 < 30m |
| Q5 | 高德 vs MapKit 国内体验？ | 逆地理成功率 > 95% |

---

## 2. PoC 范围

### 包含

- 独立 iOS PoC App（不含 UI  polish，仅调试面板）
- 最小后端：`POST /locations/batch` + Redis snapshot
- 三档上报策略实现与切换
- 真机 24h / 72h 耗电测试脚本
- 测试报告模板

### 不包含

- 好友绑定、围栏、推送证书生产环境
- Android
- 地图商业化 UI

---

## 3. PoC App 结构

PoC 验证直接在 Flutter 工程 `app/` 上进行（`LocationService` + 后端 `/v1/poc/*`）：

```
app/lib/core/location_service.dart   # geolocator 采集与上报
backend /v1/poc/locations/batch      # PoC 专用上报
backend /v1/poc/snapshot             # 最新位置快照
```

### 3.1 ShareMode 参数（与架构设计一致）

| 档位 | distanceFilter | 前台 timer | 后台策略 |
|------|----------------|------------|----------|
| realtime | 10m | 15s | 标准定位 + allowsBackgroundLocationUpdates |
| balanced | 50m | 30s | + significant location changes 辅助 |
| saver | 100m | — | significant changes + visits + 5min cap |

### 3.2 Debug 面板展示

- 当前档位、权限状态（always / whenInUse / denied）  
- 本次会话：上报次数、失败次数、队列深度  
- 电池：开始 % → 当前 %，运行时长  
- 最后上报时间与服务器 ACK  
- 手动「立即上报」「模拟 batch 50 点」  

权限配置见 `app/ios/Runner/Info.plist`（`UIBackgroundModes`、`NSLocationAlwaysAndWhenInUseUsageDescription`）。

---

## 4. 最小后端（PoC）

复用仓库 `backend/`，PoC 阶段仅需：

```
POST /v1/locations/batch   # 无 JWT，PoC token 即可
GET  /v1/poc/snapshot      # 查看最新点
GET  /health               # 健康检查
```

PoC token 通过环境变量 `POC_TOKEN=dev-poc-secret` 校验。

---

## 5. 测试用例

### TC-01 前台连续上报（1h）

1. 档位：balanced  
2. 携带设备步行 1km + 驾车 5km（或模拟器 GPX）  
3. 记录：上报间隔分布、丢点率  

**通过**：P95 间隔 ≤ 2× 配置间隔

### TC-02 后台静止（8h，过夜）

1. 档位：balanced，App 切后台  
2. 设备静止 WiFi 环境  
3. 早晨检查服务端点列与耗电  

**通过**：≥1 点/30min；耗电 < 3%

### TC-03 后台移动（2h）

1. 档位：balanced，屏幕锁定  
2. 真实外出（公交/驾车）  
3. 对比高德地图实际路径  

**通过**：轨迹连续，无 >10min 空洞

### TC-04 省电档 24h

1. 档位：saver  
2. 日常使用（混合静止/移动）  
3. 记录 Settings → 电池 → App 耗电占比  

**通过**：24h 额外耗电 < 5%

### TC-05 silent push 唤醒（需 APNs 开发证书）

1. App 后台 30min 无上报  
2. 服务端发 `content-available: 1`  
3. 计时到首次上报  

**通过**：≤ 60s（P80）

### TC-06 竞品对比（可选）

同设备同路线，并行安装时刻守护（或 Lookus），对比 24h 电池占比（设置页截图）。

---

## 6. 测试设备矩阵

| 设备 | iOS 版本 | 优先级 |
|------|----------|--------|
| iPhone 13 / 14 | 17.x | P0 |
| iPhone 11 | 16.x | P1 |
| iPhone SE 3 | 最新 | P1（小电池代表） |

---

## 7. 数据记录模板

### 单次测试记录

| 字段 | 值 |
|------|-----|
| 测试 ID | TC-02-20260618-A |
| 设备 | iPhone 14, iOS 17.5 |
| 档位 | balanced |
| 开始时间 | 23:00 |
| 结束时间 | 07:00 |
| 起始电量 | 100% |
| 结束电量 | 92% |
| 系统显示 App 耗电 | 4% |
| 上报点数 | 142 |
| 失败次数 | 2 |
| 最大间隔空洞 | 8min |
| 结论 | 通过 / 不通过 |

### 汇总报告结构

1. 执行摘要与推荐默认档位  
2. 各 TC 结果表  
3. 耗电曲线（可选 Instruments Energy Log）  
4. 风险与 MVP 调整建议  

---

## 8. 时间与分工（示意）

| 周 | 任务 |
|----|------|
| W1 D1-2 | iOS PoC App 骨架 + LocationEngine |
| W1 D3-4 | 对接 backend batch API + Debug 面板 |
| W1 D5 | TC-01、TC-02 首轮 |
| W2 D1-2 | 三档参数调优 |
| W2 D3 | TC-03、TC-04 |
| W2 D4 | APNs silent push TC-05 |
| W2 D5 | 撰写 PoC 报告，评审 MVP 参数 |

---

## 9. 产出物

- [ ] `app/` Flutter 工程真机 PoC 数据  
- [ ] PoC 测试原始数据（CSV）  
- [ ] `docs/reports/M0-PoC-report.md`  
- [ ] 架构设计 §17.3 参数修订（基于数据）  

---

## 10. 风险与退出条件

| 风险 | 退出/备选 |
|------|-----------|
| 平衡档耗电 >10% | 默认改为 saver；强化 significant changes |
| 后台被系统杀 | 检查 Background Task、减少其他后台模式 |
| 高德 SDK 体积/授权慢 | MVP 地图先用 MapKit + 服务端逆地理 |
| PoC 不通过 | 延期 MVP 1 周，不降低省电目标 |

---

## 11. 修订记录

| 版本 | 日期 | 变更 |
|------|------|------|
| v0.1 | 2026-06-17 | 初稿 |
