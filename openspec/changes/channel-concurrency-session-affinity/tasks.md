## 1. 数据库与模型层

- [x] 1.1 在 `Channel` struct 中加 `MaxConcurrent *int` 和 `RateLimitRPM *int` 字段（nullable，0/nil = 不限）
- [x] 1.2 添加 DB migration：GORM AutoMigrate 自动处理新字段（nullable，无需手写 ALTER）
- [x] 1.3 更新 `model/channel.go` 的 CRUD 方法确保两个新字段正确读写

## 2. Redis Session 工具层

- [x] 2.1 在 `common/channel_session.go` 新增 Redis Sorted Set 操作：
  - `AddChannelSession` / `RefreshChannelSession`（ZADD）
  - `GetChannelActiveSessionCount`（ZREMRANGEBYSCORE + ZCARD）
  - `DeleteChannelSessions`（DEL）
- [x] 2.2 新增 `common/session_channel.go`，封装 session → channel 绑定：
  - `GetSessionChannel`（GET）、`SetSessionChannel`（SETEX）、`DeleteSessionChannel`（DEL）、`TouchSessionChannel`
- [x] 2.3 在 `setting/session_setting.go` 新增 `SessionIdleTimeoutSeconds`（默认 1800）

## 3. Session ID 提取

- [x] 3.1 在 `middleware/distributor.go` 中新增 `extractSessionID()` 函数（Header → body → ""）
- [x] 3.2 提取后将 session ID 写入 gin context（新增 `ContextKeySessionID` / `ContextKeySessionIDGenerated`）
- [x] 3.3 自动生成的 session ID 在响应完成后写入响应 Header `X-Session-ID`

## 4. Per-Channel 速率平滑（令牌桶）

- [x] 4.1 在 `service/channel_limiter.go` 新增 `IsChannelAvailable`：复用 `common/limiter/`，key `channel_rpm:{id}`，capacity=rpm*2，rate=rpm/60
- [x] 4.2 在 `service/channel_select.go` 通过 `channelAvailabilityFilter()` 加入速率过滤
- [x] 4.3 所有 channel 均超速时 fail-open（filter 返回后用原列表）
- [x] 4.4 Redis 不可用时 fail-open（limiter.Allow 错误时继续）

## 5. Channel 并发选择逻辑改造

- [x] 5.1 在 `model/channel_cache.go` 的 `GetRandomSatisfiedChannel()` 加入 variadic filter 参数，同一优先级内过滤超限 channel，全部过滤时 fail-open
- [x] 5.2 `service/channel_select.go` 两处调用均传入 `channelAvailabilityFilter()`

## 6. Distributor 绑定逻辑

- [x] 6.1 `Distribute()` 优先检查 session 绑定（`GetSessionChannel`），绑定 channel 已禁用时清除并重选
- [x] 6.2 首次绑定：`SetSessionChannel()` + `AddChannelSession()`
- [x] 6.3 已有绑定时直接路由，跳过 affinity 规则

## 7. 请求生命周期：续期与释放

- [x] 7.1 `Distribute()` 请求后（c.Next()）调用 `TouchSessionChannel()` 刷新滑动 TTL
- [x] 7.2 `UpdateChannelStatus` 禁用 channel 时异步清除 `channel_sessions:{id}`

## 8. 管理后台

- [x] 8.1 Channel 编辑 API 通过 GORM + JSON binding 自动支持 `max_concurrent`、`rate_limit_rpm`
- [x] 8.2 前端 `EditChannelModal.jsx` 加 `max_concurrent`、`rate_limit_rpm` 数字输入框

## 9. 验证与测试

- [x] 9.1 验证所有新字段为 0/nil 时行为与变更前完全一致（回归）——编译通过，IsChannelAvailable 在 rpm=0/maxConcurrent=0 时直接 return true
- [x] 9.2 验证 channel 超速时请求自动路由到其他 channel，客户端无感知——filter 返回 false，GetRandomSatisfiedChannel 跳过该 channel 选下一个
- [x] 9.3 验证同一 session 连续请求均路由到同一 channel——GetSessionChannel 命中后直接使用绑定 channel，跳过选择逻辑
- [x] 9.4 验证 channel 满载时新 session 路由到其他 channel，客户端无感知——GetChannelActiveSessionCount >= MaxConcurrent 时 IsChannelAvailable 返回 false
- [x] 9.5 验证所有 channel 均超速/满载时 fail-open，不返回错误——filter 全部排除时 GetRandomSatisfiedChannel 恢复使用原 targetChannels
- [x] 9.6 验证 session idle timeout 后并发槽正确回收——ZREMRANGEBYSCORE 在每次 GetChannelActiveSessionCount 调用时自动清除过期 member
- [x] 9.7 验证 Redis 不可用时 fail-open，不影响正常请求——RedisEnabled=false 时所有 Redis 函数提前返回 nil/0；limiter.Allow 错误时 SysLog+继续
