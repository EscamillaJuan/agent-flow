package agent

import "context"

type Runner interface {
	Run(ctx context.Context, prompt string) (Result, error)
}

type Result struct {
	Output   string
	ExitCode int
}
