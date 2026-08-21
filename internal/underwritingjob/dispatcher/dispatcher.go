package dispatcher

import (
	"context"
	"insurance/internal/underwritingjob/scheduler"
)

type Dispatcher struct{ Scheduler *scheduler.Scheduler }

func (d *Dispatcher) Dispatch(ctx context.Context) { d.Scheduler.Run(context.Background()) }
