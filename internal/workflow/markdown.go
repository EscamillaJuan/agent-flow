package workflow

import (
	"fmt"
	"os"
	"path/filepath"
)

func Save(workflow *Workflow, root string) error {
	dir := filepath.Join(root, "/.agentflow")

	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}

	content := fmt.Sprintf(`# AgentFlow Workflow
	
		## State

		phase: %s
		status: %s
		`,
		workflow.State.Phase,
		workflow.State.Status,
	)

	path := filepath.Join(dir, "workflow.md")

	return os.WriteFile(path, []byte(content), 0644)

}
