# Bug 是什么

保单签发的超时状态在入口丢失并污染后续请求，取消后的重试继续调用下游。

# 如何触发

先创建并等待一笔短超时签发，再让新请求经过状态存储；随后取消另一笔签发并启动三次重试。

# 错误信息

issuance deadline was lost、next issuance request inherited old error context canceled、取消请求仍尝试并调用下游 3 次。
