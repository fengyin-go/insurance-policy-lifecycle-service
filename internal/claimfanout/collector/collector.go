package collector

import "context"

// Await 汇总等待：正常完成时返回 done 的结果，取消时也必须立即返回，否则等待方会被一直挂住。
func Await(ctx context.Context, done <-chan error) error {
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
