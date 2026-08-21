package builder

import "insurance/internal/quotebuild/model"

type Builder struct{}

func (Builder) Build(target *model.Quote, fail bool) {
	target.Fields["risk_score"] = "true"
	if fail {
		target.Fields["draft_rate"] = "0.92"
		panic("invalid encrypted value")
	}
	target.Finalized = true
}
