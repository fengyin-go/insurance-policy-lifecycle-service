# Bug 是什么

理赔审核错误分支未关闭结果与错误流，协调器可能提前完成，汇总器也不响应取消。

# 如何触发

依次发送有效材料和无效材料，等待消费与汇总；另在工作门未打开时观察完成信号，并取消一个等待中的汇总。

# 错误信息

result stream was not closed、claim assessment error left consumer and collector blocked、coordinator completed before worker started。
