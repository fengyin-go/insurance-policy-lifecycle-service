package coordinator

import "sync"

// Start 在收到 gate 信号后启动 worker，完成后再关闭 done。
// 关键点：wg.Add(1) 必须在启动的 worker 之外、且在 wg.Wait() 开始观察之前完成，
// 否则 Wait 可能在 Add 之前看到计数为 0，导致工作还没开始就 close(done)。
func Start(gate <-chan struct{}) (<-chan struct{}, <-chan struct{}) {
	var wg sync.WaitGroup
	done := make(chan struct{})
	started := make(chan struct{})

	wg.Add(1) // 在 worker goroutine 之外先登记，保证 Wait 一定能等到这一笔
	go func() {
		defer wg.Done()
		<-gate
		close(started) // 真正开始工作后才广播 started
	}()

	go func() {
		wg.Wait()
		close(done)
	}()
	return done, started
}
