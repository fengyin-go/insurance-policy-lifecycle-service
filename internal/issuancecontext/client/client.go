package client

import "context"

type Backend struct {
	Seen     context.Context
	Attempts int
	Calls    int
}

func (b *Backend) Call(ctx context.Context) { b.Seen = ctx; b.Calls++ }

type Client struct{ Backend *Backend }

// Request propagates the request's context downstream so that a cancelled
// issuance is visible to the backend instead of being masked by a fresh
// background context.
func (c Client) Request(ctx context.Context) {
	c.Backend.Attempts++
	c.Backend.Call(ctx)
}
