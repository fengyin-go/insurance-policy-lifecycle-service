package cache

import "insurance/internal/commissionretry/model"

// Cache 缓存佣金任务列表视图。Save 遵循版本单调规则，避免晚到的旧快照把列表倒退回更早状态。
type Cache struct{ jobs map[string]model.Job }

func New() *Cache                                { return &Cache{jobs: map[string]model.Job{}} }
func (c *Cache) Get(id string) (model.Job, bool) { job, ok := c.jobs[id]; return job, ok }

// Save 仅在缓存中不存在该任务、或新版本更高（且当前非成功终态）时写入，成功终态一经记录不再被覆盖。
func (c *Cache) Save(job model.Job) {
	cur, ok := c.jobs[job.ID]
	if !ok {
		c.jobs[job.ID] = job
		return
	}
	if cur.IsTerminalSuccess() {
		return
	}
	if job.Version <= cur.Version {
		return
	}
	c.jobs[job.ID] = job
}
