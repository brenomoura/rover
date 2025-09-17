package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMainIntegration(t *testing.T) {
	binPath := filepath.Join("../../cmd/cli", "main.go")
	inputPath := filepath.Join("../../testdata", "input.txt")

	cmd := exec.Command("go", "run", binPath)
	inputFile, err := os.Open(inputPath)
	if err != nil {
		t.Fatalf("Error opening input file: %v", err)
	}
	defer inputFile.Close()
	cmd.Stdin = inputFile

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Error running main.go: %v\nOutput: %s", err, string(output))
	}

}
