# Bug 是什么

已发布的保单快照与后台注册表共享数据，后续更新会改写旧快照，并发读取时出现数据竞争。

# 如何触发

先发布状态为 pending 的保单快照，再将同一保单状态更新为 active，同时读取旧快照并持续写入保单字段。

# 错误信息

WARNING: DATA RACE，且旧快照中的 policy_state 从 pending 变成 active。
