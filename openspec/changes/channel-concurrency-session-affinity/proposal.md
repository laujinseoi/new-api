## Why

高并发场景下存在两个互相叠加的问题：其一，大量请求在极短时间内集中打向同一个上游 channel，瞬时流量尖峰触发上游封号；其二，现有限流机制仅作用于入站侧（用户/组/模型级别），对单个 channel 的发送速率和并发量完全无控制。同时，现有 affinity 机制缺乏 session 生命周期概念，无法做到"同一会话全程粘到同一供应商"的真正粘性。核心目标：**让打向上游的流量平缓、可控，消除尖峰，降低封号概率**。

## What Changes

- **新增** per-channel RPM 速率限制（`rate_limit_rpm`），令牌桶算法平滑发送速率，0 表示不限
- **新增** per-channel 最大并发数配置（`max_concurrent`），0 表示不限
- **新增** Session ID 作为一等公民：从 Header / 请求体 / 自动生成，透传给上游
- **新增** Session 绑定 channel 机制：同一 session 全生命周期路由到同一 channel
- **新增** Channel 并发槽：active session 数 = channel 并发占用数，选 channel 时过滤已满的
- **新增** Session 空闲超时自动释放（Redis TTL 滑动窗口）
- **修改** Channel 选择逻辑：在 weight/priority 之外加入速率限制 + 并发容量双重过滤
- **修改** Distributor 中间件：加入 session 提取与绑定逻辑
- **保留** 现有 affinity 规则体系（codex cli / claude cli trace），作为 session 绑定的补充

## Capabilities

### New Capabilities

- `channel-rate-smoothing`: 每个 channel 可配置 RPM 上限，复用现有令牌桶基础设施（`common/limiter/`），选 channel 时跳过超速的，多 channel 间自动负载分散，流量曲线平缓
- `channel-concurrency-control`: 每个 channel 可配置最大并发数，Redis Sorted Set 实时计数活跃 session，选 channel 时跳过已满的，客户端无感知
- `session-channel-affinity`: Session ID 提取（Header → 请求体 → 自动生成）、绑定到 channel、生命周期管理（滑动 TTL 续期、空闲自动释放）

### Modified Capabilities

（无现有 spec 需要变更）

## Impact

- **`model/channel.go`** — 新增 `MaxConcurrent`、`RateLimitRPM` 字段，DB migration
- **`middleware/distributor.go`** — Session ID 提取、绑定、并发槽获取
- **`service/channel_affinity.go`** — Session 绑定逻辑
- **`service/channel_select.go`** — 选 channel 时双重过滤（RPM + 并发）
- **`relay/controller.go`** — 请求结束时刷新 session TTL
- **`common/limiter/`** — 复用现有令牌桶，新增 per-channel key 前缀
- **Redis** — 新增 key：`channel_sessions:{id}`（Sorted Set）、`session_channel:{sid}`（String）、`channel_rpm_limiter:{id}`（令牌桶 Hash）
- **Admin API / 前端** — Channel 编辑页加 `max_concurrent`、`rate_limit_rpm` 配置项
- **无 breaking change**：所有新字段默认 0/nil，行为与当前完全一致
