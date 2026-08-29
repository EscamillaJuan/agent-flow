package workflow

import (
	"os"
	"path/filepath"
)

func SaveRequest(root string, feature string) error {
	dir := filepath.Join(root, "/.agentflow")

	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}

	content := `# Feature Request 
	
	## Description
	` + feature + `
	`

	path := filepath.Join(dir, "request.md")

	return os.WriteFile(path, []byte(content), 0644)
}
