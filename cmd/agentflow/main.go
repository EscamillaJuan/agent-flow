package main

import (
	"agentflow/internal/human"
	"agentflow/internal/workflow"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: agentflow <command>")
		fmt.Println()
		fmt.Println("Commands: ")
		fmt.Println("  start     Start a new workflow")
		return
	}

	switch os.Args[1] {
	case "start":
		startWorkflow()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
	}
}

func startWorkflow() {
	if workflow.Exists(".") {
		fmt.Println("A workflow already exists.")
		fmt.Println("Use `agentflow resume` to continue it.")

		return
	}

	wf := workflow.New()
	wf.Start()

	if err := workflow.Save(wf, "."); err != nil {
		fmt.Printf("Error creating workflow: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("AgentFlow workflow started.")
	fmt.Println()

	feature, err := human.ReadLine(
		"Describe the feature you want to build:\n> ",
	)

	if err != nil {
		fmt.Printf("Error reading feature: %v\n", err)
		os.Exit(1)
	}

	if feature == "" {
		fmt.Println("Feature cannot be empty.")
		os.Exit(1)
	}

	if err := workflow.SaveRequest(".", feature); err != nil {
		fmt.Printf("Error saving request: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("Feature request saved.")
}
