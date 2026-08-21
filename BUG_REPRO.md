# Bug 是什么

核保请求取消后重试任务仍继续访问风控，关闭流程无法及时结束。

# 如何触发

启动三次核保尝试，第一次风控调用完成后取消请求，再放行剩余两次并执行关闭。

# 错误信息

shutdown waited on a cancelled underwriting，风控调用数从 1 增长到 3。
