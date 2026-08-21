package model

// Job 表示一笔佣金发放任务。Version 为单调递增的版本号，用于保证成功状态不被晚到的旧回调覆盖。
type Job struct {
	ID, State string
	Version   int
}

// StateSuccess 表示佣金已发放成功的终态。
const StateSuccess = "success"

// IsTerminalSuccess 报告当前状态是否已是成功终态。
func (j *Job) IsTerminalSuccess() bool { return j.State == StateSuccess }

// Apply 按 version 单调推进：仅当新版本更高（且当前非成功终态）时才覆盖状态。
// 成功是吸收态——一旦成功，后续任何回调（含旧版本）都不再改动状态，直接判定为不应用。
func (j *Job) Apply(version int, state string) bool {
	if j.IsTerminalSuccess() {
		return false
	}
	if version <= j.Version {
		return false
	}
	j.Version = version
	j.State = state
	return true
}
