## ADDED Requirements

### Requirement: Channel max concurrent configuration
每个 channel SHALL 支持配置 `max_concurrent` 整数字段（存储于数据库）。值为 0 或 NULL 表示不限制，值 > 0 表示该 channel 最多允许同时服务的 active session 数。

#### Scenario: MaxConcurrent 为 0 时不限制
- **WHEN** channel 的 `max_concurrent` 为 0 或 NULL
- **THEN** 系统 SHALL 不对该 channel 进行并发过滤，行为与变更前完全一致

#### Scenario: 配置正整数上限
- **WHEN** 管理员将 channel `max_concurrent` 设为正整数 N
- **THEN** 系统 SHALL 拒绝将新 session 分配到该 channel，当该 channel 的 active session 数 >= N

### Requirement: Active session count tracking
系统 SHALL 使用 Redis Sorted Set（key: `channel_sessions:{channel_id}`，member: session_id，score: last_seen_unix_ts）追踪每个 channel 的活跃 session 数。

#### Scenario: 分配新 session 时写入
- **WHEN** 一个 session 被绑定到某 channel
- **THEN** 系统 SHALL 执行 `ZADD channel_sessions:{channel_id} {now} {session_id}`

#### Scenario: 每次请求续期
- **WHEN** 已绑定 session 的请求到达并完成转发
- **THEN** 系统 SHALL 更新 `ZADD channel_sessions:{channel_id} {now} {session_id}`，刷新 score（滑动 TTL）

#### Scenario: 过期 session 自动清理
- **WHEN** 查询 channel 的 active session 数之前
- **THEN** 系统 SHALL 先执行 `ZREMRANGEBYSCORE channel_sessions:{channel_id} 0 {now - idle_timeout}`，移除所有超过 idle_timeout 未活跃的 session

### Requirement: Channel selection filters out full channels
系统 SHALL 在选择 channel 时，跳过 active session 数已达 `max_concurrent` 上限的 channel。

#### Scenario: 有可用 channel 时过滤满载
- **WHEN** 请求到来，部分 channel 已达并发上限
- **THEN** 系统 SHALL 仅从未满载的 channel 中按 weight/priority 选择，客户端收到正常响应

#### Scenario: 所有 channel 均满时降级
- **WHEN** 所有满足 model/group 条件的 channel 的 active session 数均 >= max_concurrent
- **THEN** 系统 SHALL 降级为 fail-open：忽略并发限制，按原有 weight/priority 逻辑选择 channel

#### Scenario: Redis 不可用时降级
- **WHEN** Redis 查询 channel active session 数时发生错误
- **THEN** 系统 SHALL 视该 channel 为未满载，继续正常选择（fail-open）
