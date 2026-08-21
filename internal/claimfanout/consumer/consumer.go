package consumer

import (
	"context"

	"insurance/internal/claimfanout/producer"
)

// Drain 消费 producer 的结果流与错误流，任一来源先结束（关闭或取消）都让整条流程收住，
// 避免汇总一直卡在未关闭的 channel 上。
func Drain(ctx context.Context, stream producer.Stream) <-chan error {
	done := make(chan error, 1)
	go func() {
		// results 与 errors 都要先排空：producer 在出错分支会向 errors 发送后返回，
		// 若此处只 range results 会永远阻塞，因此用 select 同时关注两侧。
		var firstErr error
		var resultsOpen, errorsOpen = true, true
		for resultsOpen || errorsOpen {
			select {
			case <-ctx.Done():
				done <- ctx.Err()
				return
			case r, ok := <-stream.Results:
				if !ok {
					// 结果流关闭：必须继续排空错误流，否则 producer 的 errors <- 会卡住。
					resultsOpen = false
					stream.Results = nil
					continue
				}
				_ = r
			case err, ok := <-stream.Errors:
				if !ok {
					errorsOpen = false
					stream.Errors = nil
					continue
				}
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		done <- firstErr
	}()
	return done
}
