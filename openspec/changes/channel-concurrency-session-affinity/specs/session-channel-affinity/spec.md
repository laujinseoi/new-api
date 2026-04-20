## ADDED Requirements

### Requirement: Session ID extraction
系统 SHALL 按优先级从请求中提取 Session ID：
1. HTTP Header `X-Session-ID`
2. 请求体 JSON 路径（复用现有 affinity KeySources 配置，如 `metadata.user_id`）
3. 若均无，自动生成 UUID（格式：`{user_id}:{uuid_v4}`）

#### Scenario: Header 提取
- **WHEN** 请求携带 `X-Session-ID: abc123`
- **THEN** 系统 SHALL 使用 `abc123` 作为 session ID

#### Scenario: 请求体提取
- **WHEN** 请求无 `X-Session-ID` Header，但请求体包含配置的 JSON 路径值（如 `metadata.user_id`）
- **THEN** 系统 SHALL 使用该字段值作为 session ID

#### Scenario: 自动生成
- **WHEN** Header 和请求体均无法提取 session ID
- **THEN** 系统 SHALL 生成 `{user_id}:{uuid_v4}` 格式的 session ID，并在响应 Header `X-Session-ID` 中返回给客户端

### Requirement: Session-channel binding
系统 SHALL 将 session ID 绑定到选定的 channel，后续同一 session 的请求直接路由到绑定的 channel，无需重新选择。

#### Scenario: 首次绑定
- **WHEN** session 无已有绑定记录
- **THEN** 系统 SHALL 按正常 channel 选择逻辑（考虑并发上限过滤）选定 channel，并将绑定写入 Redis（key: `session_channel:{session_id}`，value: channel_id，TTL: idle_timeout）

#### Scenario: 已绑定 session 路由
- **WHEN** 请求携带已绑定的 session ID，且绑定的 channel 仍处于 enabled 状态
- **THEN** 系统 SHALL 直接使用绑定的 channel，跳过 affinity 规则匹配和随机选择

#### Scenario: 绑定 channel 已禁用时重选
- **WHEN** 请求携带已绑定的 session ID，但绑定的 channel 已被禁用（status != 1）
- **THEN** 系统 SHALL 清除该 session 绑定，重新选择可用 channel 并建立新绑定

### Requirement: Session binding priority over affinity rules
系统 SHALL 在路由决策中优先使用 session 绑定，现有 affinity 规则作为次级机制。

#### Scenario: Session 绑定优先
- **WHEN** 请求既有有效 session 绑定，又匹配现有 affinity 规则（如 codex cli trace）
- **THEN** 系统 SHALL 使用 session 绑定的 channel，不执行 affinity 规则查找

#### Scenario: 无 session 绑定时回退 affinity
- **WHEN** 请求无有效 session 绑定（首次或已过期）
- **THEN** 系统 SHALL 按现有顺序执行：affinity 规则匹配 → 随机选 channel

### Requirement: Session idle timeout and auto-release
系统 SHALL 使用滑动 TTL 管理 session 生命周期：每次请求刷新 TTL，超过 idle_timeout 未活跃的 session 自动释放（并发槽自动回收）。

#### Scenario: 请求刷新 TTL
- **WHEN** 已绑定 session 的请求完成（成功或失败）
- **THEN** 系统 SHALL 刷新 `session_channel:{session_id}` 的 TTL 为 idle_timeout

#### Scenario: 空闲超时自动过期
- **WHEN** session 超过 idle_timeout 无新请求
- **THEN** Redis TTL 到期，`session_channel:{session_id}` 自动删除，并发槽在下次 ZREMRANGEBYSCORE 时回收，无需显式调用

#### Scenario: idle_timeout 可配置
- **WHEN** 管理员修改系统配置中的 `session_idle_timeout_seconds`
- **THEN** 新建立的 session 绑定 SHALL 使用新的 TTL 值；存量 session 在下次请求时刷新为新值
