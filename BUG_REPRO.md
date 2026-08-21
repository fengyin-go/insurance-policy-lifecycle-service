# Bug 是什么

复用客户请求对象后，病史备注跨客户残留，延迟审计读取到下一个客户的身份。

# 如何触发

结束客户 A 的请求并延迟审计，在审计落盘前让客户 B 复用同一个请求对象。

# 错误信息

customer-b inherited notes [medical-a medical-b]，客户 A 的审计变为 customer-b。
