// Package job contains scheduled-task adapters.
package job

import "context"

type Runner interface{ Run(context.Context) error }

type ReconcileJob struct{ runner Runner }

func (j ReconcileJob) Execute(ctx context.Context) error { return j.runner.Run(ctx) }
