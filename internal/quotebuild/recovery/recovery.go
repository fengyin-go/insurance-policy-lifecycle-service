package recovery

import (
	"fmt"
	"insurance/internal/quotebuild/builder"
	"insurance/internal/quotebuild/model"
)

type Recoverer struct{ Builder builder.Builder }

// Capture runs Build and converts a panic into a returned error. On failure
// the returned quote is nil so callers can never observe a half-built result;
// success returns the finalized quote built into target.
func (r Recoverer) Capture(target *model.Quote, fail bool) (result *model.Quote, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = nil
			err = fmt.Errorf("build failed: %v", recovered)
		}
	}()
	r.Builder.Build(target, fail)
	return target, nil
}
