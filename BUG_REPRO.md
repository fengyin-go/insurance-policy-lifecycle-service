# Bug 是什么

第二次保费导入会覆盖第一笔保单在缓存和导出队列中的内容。

# 如何触发

先提交保单 A 的 12000，随后提交保单 B 的 09000，再读取保单 A 的缓存和导出结果。

# 错误信息

first premium import became 09000，exported first premium import became 09000。
