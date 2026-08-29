package agent

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

type ClaudeCodeRunner struct {
	Command string
}

func NewClaudeCodeRunner() *ClaudeCodeRunner {
	return &ClaudeCodeRunner{
		Command: "claude",
	}
}

func (r *ClaudeCodeRunner) Run(
	ctx context.Context,
	prompt string,
) (Result, error) {
	cmd := exec.CommandContext(
		ctx,
		r.Command,
		"-p",
		prompt,
	)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := Result{
		Output: stdout.String(),
	}

	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitError.ExitCode()
		}

		return result, fmt.Errorf(
			"claude code failed: %w\n%s",
			err,
			stderr.String(),
		)
	}

	return result, nil
}
