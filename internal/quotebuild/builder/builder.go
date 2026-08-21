package builder

import "insurance/internal/quotebuild/model"

type Builder struct{}

// Build constructs the quote on a local candidate and only commits it to
// target once the build is fully complete. A panic mid-build leaves the
// caller's target untouched, so a failed build can never pollute an
// existing stable quote with draft fields.
func (Builder) Build(target *model.Quote, fail bool) {
	candidate := &model.Quote{Fields: make(map[string]string, len(target.Fields)+1)}
	for k, v := range target.Fields {
		candidate.Fields[k] = v
	}
	candidate.Fields["risk_score"] = "true"
	if fail {
		candidate.Fields["draft_rate"] = "0.92"
		panic("invalid encrypted value")
	}
	candidate.Finalized = true

	// Atomic publish: commit the fully-built candidate in a single step,
	// reached only on a complete build.
	*target = *candidate
}
