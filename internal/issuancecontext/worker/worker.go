package worker

import (
	"context"

	"insurance/internal/issuancecontext/client"
)

type Worker struct{ Client client.Client }

// Retry calls the client up to attempts times, but stops as soon as the
// request's context is cancelled so a cancelled issuance does not keep
// hitting the downstream.
func (w Worker) Retry(ctx context.Context, attempts int) {
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return
		}
		w.Client.Request(ctx)
	}
}
