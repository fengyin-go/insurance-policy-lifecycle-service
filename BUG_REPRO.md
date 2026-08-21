# Bug 是什么

佣金重试重复执行外部发放，旧回调还能覆盖成功终态和列表缓存。

# 如何触发

对同一佣金执行两次发放尝试，第二次成功后再送达首轮处理中回调，并让旧版本写入缓存。

# 错误信息

commission payout executed 2 times，任务与缓存都从 success 退回 running 版本 1。
