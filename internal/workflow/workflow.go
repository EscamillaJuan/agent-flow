package workflow

import (
	"os"
	"path/filepath"
)

type Workflow struct {
	State WorkflowState
}

func New() *Workflow {
	return &Workflow{
		State: WorkflowState{
			Phase:  PhaseRequest,
			Status: StatusPending,
		},
	}
}

func (w *Workflow) Start() {
	w.State.Status = StatusRunning
}

func Exists(root string) bool {
	path := filepath.Join(root, "/.agentflow", "workflow.md")

	_, err := os.Stat(path)

	return err == nil
}
