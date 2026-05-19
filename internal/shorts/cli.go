package shorts

import (
	"flag"
	"fmt"
)

// Run is the entry point for the 'shorts' subcommand.
func Run(args []string) int {
	if len(args) < 1 {
		fmt.Println("Usage: extwiz shorts <command> [arguments]")
		fmt.Println("Commands:")
		fmt.Println("  init      Initialize a new shorts project")
		fmt.Println("  workflow  Run a structured workflow")
		return 1
	}

	command := args[0]
	switch command {
	case "init":
		return runInit(args[1:])
	case "workflow":
		return runWorkflow(args[1:])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		return 1
	}
}

func runInit(args []string) int {
	initCmd := flag.NewFlagSet("init", flag.ExitOnError)
	sourceFile := initCmd.String("source", "", "Path to the raw source video")

	if len(args) < 1 {
		fmt.Println("Usage: extwiz shorts init <project-name> --source <video-path>")
		return 1
	}

	projectName := args[0]
	initCmd.Parse(args[1:])

	if *sourceFile == "" {
		fmt.Println("Error: --source flag is required")
		return 1
	}

	err := InitProject(projectName, *sourceFile)
	if err != nil {
		fmt.Printf("Error initializing project: %v\n", err)
		return 1
	}

	fmt.Printf("Project '%s' initialized successfully.\n", projectName)
	return 0
}

func runWorkflow(args []string) int {
	workflowCmd := flag.NewFlagSet("workflow", flag.ExitOnError)
	
	if len(args) < 1 {
		fmt.Println("Usage: extwiz shorts workflow run <project-name> --preset <preset>")
		return 1
	}

	subcommand := args[0]
	if subcommand != "run" {
		fmt.Println("Usage: extwiz shorts workflow run <project-name> --preset <preset>")
		return 1
	}

	if len(args) < 2 {
		fmt.Println("Error: project name is required")
		return 1
	}

	projectName := args[1]
	preset := workflowCmd.String("preset", "", "Preset workflow to run (e.g., auto-edit)")
	workflowCmd.Parse(args[2:])

	if *preset == "" {
		fmt.Println("Error: --preset flag is required")
		return 1
	}

	err := RunWorkflow(projectName, *preset)
	if err != nil {
		fmt.Printf("Error running workflow: %v\n", err)
		return 1
	}

	return 0
}
