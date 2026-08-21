package worker

import "insurance/internal/commissionretry/model"

// Complete 应用"发放成功"结果。沿用 Job 的单调版本规则：旧版本不会覆盖已记录的成功状态。
func Complete(job *model.Job, version int) { job.Apply(version, model.StateSuccess) }

// LateCallback 处理晚到的回调。仅当其版本高于当前版本、且任务尚未成功时才回退到运行态；
// 否则被忽略，避免把已成功状态倒退回 running。
func LateCallback(job *model.Job, version int) { job.Apply(version, "running") }
