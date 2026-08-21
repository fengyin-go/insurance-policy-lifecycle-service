package recovery

import (
	"fmt"
	"insurance/internal/quotebuild/builder"
	"insurance/internal/quotebuild/model"
)

type Recoverer struct{ Builder builder.Builder }

func (r Recoverer) Capture(target *model.Quote, fail bool) (result *model.Quote, err error) {
	result = target
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("build failed: %v", recovered)
		}
	}()
	r.Builder.Build(target, fail)
	return result, nil
}
