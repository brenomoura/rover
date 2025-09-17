package input

import (
	"reflect"
	"testing"

	"github.com/brenomoura/rover-project/internal/domain"
)

func TestCreatePlateau(t *testing.T) {
	parser := NewParser()
	plateau, err := parser.createPlateau("5 5")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if plateau.Width != 5 || plateau.Height != 5 {
		t.Errorf("Expected plateau 5x5, got %dx%d", plateau.Width, plateau.Height)
	}
}

func TestCreateRover(t *testing.T) {
	parser := NewParser()
	plateau := domain.Plateau{Width: 5, Height: 5}
	rover, err := parser.createRover("1 2 N", "LMLMLMLMM", plateau)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if rover.X != 1 || rover.Y != 2 || rover.Orientation != "N" {
		t.Errorf("Expected rover at 1 2 N, got %d %d %s", rover.X, rover.Y, rover.Orientation)
	}
	expectedInstructions := []string{"L", "M", "L", "M", "L", "M", "L", "M", "M"}
	if !reflect.DeepEqual(rover.Instructions, expectedInstructions) {
		t.Errorf("Expected instructions %v, got %v", expectedInstructions, rover.Instructions)
	}
}

func TestProcessInputs(t *testing.T) {
	parser := NewParser()
	inputs := []string{
		"5 5",
		"1 2 N",
		"LMLMLMLMM",
		"3 3 E",
		"MMRMMRMRRM",
	}
	rovers, err := parser.processInputs(inputs)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(*rovers) != 2 {
		t.Errorf("Expected 2 rovers, got %d", len(*rovers))
	}
	if (*rovers)[0].X != 1 || (*rovers)[0].Y != 2 || (*rovers)[0].Orientation != "N" {
		t.Errorf("First rover position incorrect: %v", (*rovers)[0])
	}
	if (*rovers)[1].X != 3 || (*rovers)[1].Y != 3 || (*rovers)[1].Orientation != "E" {
		t.Errorf("Second rover position incorrect: %v", (*rovers)[1])
	}
}
