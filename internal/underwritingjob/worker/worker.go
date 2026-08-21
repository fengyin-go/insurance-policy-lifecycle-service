package worker

import (
	"context"
	"insurance/internal/underwritingjob/client"
)

type Worker struct{ Client *client.Client }

func (w *Worker) Attempt(ctx context.Context) { w.Client.Send() }
