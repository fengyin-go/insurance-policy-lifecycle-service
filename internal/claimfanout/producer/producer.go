package producer

import "errors"

type Stream struct {
	Results <-chan string
	Errors  <-chan error
}

func Start(items []string) Stream {
	results := make(chan string)
	failures := make(chan error)
	go func() {
		// 无论正常结束还是遇到无效材料报错，都要关闭两条结果流，
		// 否则下游 consumer 会一直卡在接收上，汇总永远收不住。
		defer close(results)
		defer close(failures)
		for _, item := range items {
			if item == "invalid-document" {
				failures <- errors.New("claim document rejected")
				return
			}
			results <- item
		}
	}()
	return Stream{Results: results, Errors: failures}
}
