// main.go

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
)

// runCommand executes a command and prints its output to stdout/stderr.
// It returns the command's exit code.
func runCommand(name string, args ...string) (int, error) {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		// Try to get the exit code
		if exitError, ok := err.(*exec.ExitError); ok {
			return exitError.ExitCode(), nil
		}
		// Could be a different error (e.g., command not found)
		return 1, err
	}
	// Command was successful
	return 0, nil
}

func main() {
	// Define and parse the --path flag
	path := flag.String("path", ".", "The directory of the Terraform code to check.")
	flag.Parse()

	// Change to the specified directory
	if err := os.Chdir(*path); err != nil {
		log.Fatalf("❌ Failed to change directory to %s: %v", *path, err)
	}
	fmt.Printf("✅ Changed directory to: %s\n", *path)

	// --- Step 1: Terraform Init ---
	fmt.Println("\n🔄 Running 'terraform init'...")
	initCode, err := runCommand("terraform", "init", "-input=false", "-no-color")
	if err != nil || initCode != 0 {
		log.Fatalf("❌ Error running 'terraform init'. Exit code: %d, Error: %v", initCode, err)
	}
	fmt.Println("✅ 'terraform init' completed successfully.")

	// --- Step 2: Terraform Plan ---
	fmt.Println("\n🔍 Running 'terraform plan' to detect drift...")
	planCode, err := runCommand("terraform", "plan", "-detailed-exitcode", "-no-color", "-input=false")
	if err != nil {
		// This handles cases where the command itself cannot be run
		log.Fatalf("❌ Critical error running 'terraform plan': %v", err)
	}

	// --- Step 3: Interpret the Exit Code ---
	fmt.Println("\n--- Drift Detection Result ---")
	switch planCode {
	case 0:
		fmt.Println("✅ No drift detected. Your infrastructure matches the configuration.")
		os.Exit(0)
	case 1:
		fmt.Println("❌ Error running 'terraform plan'. Check the output above for details.")
		os.Exit(1)
	case 2:
		fmt.Println("🚨 Drift detected! The 'plan' output above shows the differences.")
		os.Exit(1) // Exit with a failure code to fail the CI/CD pipeline
	default:
		fmt.Printf("❓ Unknown exit code from 'terraform plan': %d\n", planCode)
		os.Exit(1)
	}
}