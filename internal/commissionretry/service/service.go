package service

// Effects 记录佣金发放的副作用。同一 jobID 只发放一次，避免"首次失败、重试成功"时钱付两遍。
type Effects struct{ paid map[string]bool }

func NewEffects() *Effects { return &Effects{paid: map[string]bool{}} }

// Trigger 执行佣金发放。同一 jobID 首次调用记录发放，后续重试（任意 attempt）视为幂等空操作。
func (e *Effects) Trigger(jobID string, attempt int) {
	if e.paid[jobID] {
		return
	}
	e.paid[jobID] = true
}

// Total 返回已发放的佣金笔数（按 jobID 去重）。
func (e *Effects) Total() int { return len(e.paid) }
