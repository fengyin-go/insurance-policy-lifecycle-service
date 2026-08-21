# Bug 是什么

理赔附件批处理未及时释放句柄，第三份附件未处理，事务和审计却显示成功。

# 如何触发

把句柄池上限设为 2，依次处理 identity、invoice、report 三份理赔附件。

# 错误信息

success response covered only 2 of 3 claim documents，审计状态为 success 且事务已提交。
