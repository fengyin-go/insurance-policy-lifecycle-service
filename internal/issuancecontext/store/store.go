package store

import "context"

// Store resolves the context bound to a request.
//
// Each issuance request must run against its own context: a previous request
// that timed out or was cancelled must never leak into the next one. A stored
// (cached) context is exactly how that leak happens — once one request is
// cancelled every subsequent request would inherit the cancellation — so we
// never hand back a context owned by a prior request. The request's own
// context is always authoritative.
type Store struct{}

// Remember is retained for API compatibility but holds no per-request state,
// since caching a context across requests would let a cancelled issuance
// surface in the next request.
func (s *Store) Remember(ctx context.Context) {}

// For always returns the caller's own ctx, so no request inherits a stale
// cancelled/timed-out context from a prior request.
func (s *Store) For(ctx context.Context) context.Context {
	return ctx
}
