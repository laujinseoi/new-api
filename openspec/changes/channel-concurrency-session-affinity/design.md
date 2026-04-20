## Context

new-api 是一个 Go + Gin 实现的 AI API 网关，聚合 40+ 上游供应商。当前限流机制仅在入站侧（用户/组/模型级别）生效，channel 选择基于 weight + priority，不感知 channel 当前发送速率和并发状态。高并发时多个请求同时路由到同一 channel，形成流量尖峰，触发上游封号。

核心问题是**流量尖峰**而非总量超限——即使平均 RPM 不高，短时间的 burst 也足以触发封号。需要在出站侧（channel 级别）同时控制：速率（平均 RPM）和并发（active sessions）。

## Goals / Non-Goals

**Goals:**
- 每个 channel 可配置 RPM 上限，令牌桶平滑发送速率，消除尖峰
- 每个 channel 可配置最大并发数（active sessions），选 channel 时过滤已满的
- Session ID 从 Header / 请求体提取，或网关自动生成，作为路由粒度
- 同一 session 全生命周期绑定同一 channel（滑动 TTL 续期）
- Session 空闲超时后自动释放并发槽，无需显式关闭
- 所有新字段默认 0/nil 时行为与当前完全一致（向后兼容）

**Non-Goals:**
- 跨节点 session 迁移（Redis 已提供分布式一致性，无需额外处理）
- 显式 session close API（用超时自动释放代替）
- 修改现有 affinity 规则（codex cli / claude cli trace），两套机制并存
- 客户端可见的限速报错（目标是透明切换，而非拒绝）

## Decisions

### D1：并发度量单位 = Active Session 数，而非 in-flight 请求数

**选择**：用 Redis Hash `channel_sessions:{id}` 存 `session_id → last_seen_ts`，并发 = HLEN。  
**备选**：Redis `INCR`/`DECR` 计数 in-flight 请求数。  
**原因**：in-flight 计数在 crash 或网络异常时会泄漏（need TTL 兜底复杂）；session-based 计数天然有 TTL 滑动窗口，session 空闲自动过期，更稳健。对 AI 对话场景"一个用户会话"的语义也更准确。

### D2：Session ID 提取优先级

优先级：`X-Session-ID` Header → 请求体 JSON 路径（复用现有 affinity KeySources） → 自动生成 UUID。  
自动生成的 session ID 写入响应 Header `X-Session-ID` 透传回客户端，后续请求可携带。  
**原因**：兼容 Claude Code CLI（原生携带 session header）、现有 affinity 规则（gjson 提取），同时对无 session 概念的客户端提供降级（自动生成）。

### D3：Session 绑定存储：Redis Hash + 滑动 TTL

```
Key:   channel_sessions:{channel_id}       (Hash)
Field: {session_id}
Value: {last_seen_unix_ts}
TTL:   在 channel field 级别用 ZADD 实现滑动窗口，或周期性清理过期 field
```

选用 Redis Sorted Set（ZADD score=ts）替代 Hash，支持 `ZREMRANGEBYSCORE` 批量清理过期 session：

```
Key:   channel_sessions:{channel_id}       (Sorted Set)
Member: {session_id}
Score:  last_seen_unix_ts
```

清理：选 channel 时调用 `ZREMRANGEBYSCORE key 0 (now - idle_timeout)` 再 ZCARD 取当前并发。  
**原因**：Sorted Set 原生支持按时间清理，无需额外 janitor goroutine；ZCARD 是 O(1)。

### D4：并发槽获取时机

在 `middleware/distributor.go` 选完 channel 后、发请求前执行 `ZADD`（不是在请求结束后）。  
请求结束时更新 `last_seen_ts`（ZADD 刷新 score），session 空闲自动过期，不需 ZREM。  
**原因**：请求结束后才 ZADD 会导致 channel 选择时看到旧的并发数；提前占位更准确。

### D5：Per-Channel 速率平滑：令牌桶

**选择**：复用 `common/limiter/limiter.go` 现有令牌桶（Redis Lua 脚本实现），每个 channel 独立一个 limiter key `channel_rpm:{channel_id}`。  
配置：`Capacity = rpm`，`Rate = rpm`（每秒补充 rpm/60 个令牌），`Requested = 1`（每次请求消耗 1 token）。

```
CHANNEL RPM = 60：
  令牌桶 capacity=60，rate=60/min = 1/s
  高峰时 60 个令牌快速消耗 → 后续每秒只补 1 个 → 自然平滑为 1 req/s
```

选 channel 时：`limiter.Allow()` 返回 false → 跳过该 channel（不等待，直接选下一个）。  
**原因**：不等待而是跳过可以避免请求堆积；多 channel 轮转天然将流量分散，消除单点尖峰。

**备选**：漏桶（严格匀速）。拒绝：漏桶需要维护队列，实现更复杂；令牌桶跳过策略配合多 channel 路由已能达到平滑效果。

### D6：选 channel 时的双重过滤策略

```
候选 channels（已按 priority + weight 排序）
  ↓
过滤①：RateLimitRPM > 0 且 limiter.Allow() = false → 跳过（速率超限）
  ↓
过滤②：MaxConcurrent > 0 且 ActiveSessions >= MaxConcurrent → 跳过（并发超限）
  ↓
如果所有 channel 均被过滤 → fail-open：忽略两项限制，按原有逻辑选（保障服务可用性）
```

**原因**：fail-open 保证在极端情况下请求不丢失，宁可偶尔超限也不让客户端报错。

### D7：与现有 Affinity 的关系

Session affinity（本方案）优先级高于现有 affinity 规则：
1. 若存在 session 绑定 → 直接用绑定的 channel（跳过 affinity 规则匹配）
2. 若无 session 绑定 → 走现有 affinity 规则（codex/claude cli trace）
3. 若 affinity 也无命中 → 随机选满足条件的 channel

## Risks / Trade-offs

- **Redis 单点** → 已有 Redis 依赖，与现有 affinity 同等风险；Redis 不可用时 fail-open（跳过所有限制）
- **Session ID 碰撞** → UUID v4 碰撞概率可忽略；自动生成时加 user_id 前缀进一步降低碰撞
- **Idle timeout 过短导致频繁换 channel** → 默认 idle timeout 建议 30min，可配置
- **Sorted Set ZCARD 在极高 QPS 下的竞争** → ZREMRANGEBYSCORE + ZCARD 非原子；可接受最终一致，短暂超限不影响正确性
- **令牌桶 capacity 设置** → capacity 过小会抑制合理的短时 burst；建议 capacity = rpm * 2（允许 2 倍短时 burst），rate = rpm/min

## Migration Plan

1. DB migration 加 `max_concurrent`、`rate_limit_rpm` 字段（nullable，默认 NULL = 不限）
2. 部署新代码：所有新字段 NULL/0 时完全兼容旧行为
3. 管理员按需为高风险 channel 配置 RateLimitRPM 和 MaxConcurrent
4. 回滚：删除 Redis key `channel_sessions:*`、`channel_rpm:*` 即可清空状态；回滚代码后行为恢复原状

## Open Questions

- idle_timeout 默认值：30min 是否合适？对长对话（>1h）需要客户端续约（每次请求自动续）
- 是否需要管理后台展示当前各 channel 的 active session 列表？（建议 v2 做）
