## ADDED Requirements

### Requirement: Channel RPM rate limit configuration
每个 channel SHALL 支持配置 `rate_limit_rpm` 整数字段（存储于数据库）。值为 0 或 NULL 表示不限制，值 > 0 表示该 channel 每分钟最多向上游发送的请求数上限。

#### Scenario: rate_limit_rpm 为 0 时不限速
- **WHEN** channel 的 `rate_limit_rpm` 为 0 或 NULL
- **THEN** 系统 SHALL 不对该 channel 进行速率过滤，行为与变更前完全一致

#### Scenario: 配置正整数 RPM 上限
- **WHEN** 管理员将 channel `rate_limit_rpm` 设为正整数 N
- **THEN** 系统 SHALL 使用令牌桶算法控制该 channel 的请求速率，桶容量为 N*2（允许短时 burst），补充速率为 N/min

### Requirement: Token bucket per channel via existing limiter infrastructure
系统 SHALL 复用 `common/limiter/limiter.go` 的令牌桶实现，为每个配置了 `rate_limit_rpm` 的 channel 创建独立 limiter，Redis key 为 `channel_rpm:{channel_id}`。

#### Scenario: 令牌充足时放行
- **WHEN** channel 令牌桶有剩余令牌，且请求到来
- **THEN** 系统 SHALL 消耗 1 个令牌，允许该 channel 处理此请求

#### Scenario: 令牌耗尽时跳过该 channel
- **WHEN** channel 令牌桶已空（当前 RPM 已达上限）
- **THEN** 系统 SHALL 跳过该 channel，继续尝试其他可用 channel，不向客户端返回错误

#### Scenario: Redis 不可用时 fail-open
- **WHEN** 查询 channel 令牌桶时 Redis 发生错误
- **THEN** 系统 SHALL 视该 channel 为未超速，继续正常选择（fail-open）

### Requirement: Multi-channel load distribution for traffic smoothing
系统 SHALL 通过多 channel 之间的自动路由分散，将高并发请求分布到多个上游，消除单一 channel 的流量尖峰。

#### Scenario: 当前 channel 超速时自动切换
- **WHEN** 优先级最高的 channel 已达 RPM 上限，且存在其他可用 channel
- **THEN** 系统 SHALL 自动将请求路由到下一个未超速的 channel，客户端收到正常响应，无任何错误提示

#### Scenario: 所有 channel 均超速时降级
- **WHEN** 所有满足 model/group 条件的 channel 均已达 RPM 上限
- **THEN** 系统 SHALL 降级为 fail-open：忽略速率限制，按原有 weight/priority 逻辑选择 channel，优先保障服务可用性

### Requirement: Rate limit visible in channel status
系统 SHALL 在 channel 监控数据中展示当前 RPM 使用量（实际 RPM vs 配置上限），供管理员调优配置。

#### Scenario: 管理员可查看当前 RPM
- **WHEN** 管理员查看 channel 详情或监控面板
- **THEN** 系统 SHALL 展示该 channel 过去 1 分钟的实际请求数，以及配置的 `rate_limit_rpm` 上限
