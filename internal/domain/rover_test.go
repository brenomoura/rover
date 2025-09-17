package domain

import (
	"testing"
)

func TestNewRoverInitialization(t *testing.T) {
	plateau := Plateau{Width: 5, Height: 5}
	instructions := []string{"L", "M", "R"}
	rover := NewRover(1, 2, NorthOrientation, instructions, plateau)

	if rover.X != 1 || rover.Y != 2 {
		t.Errorf("Expected position (1,2), got (%d,%d)", rover.X, rover.Y)
	}
	if rover.Orientation != NorthOrientation {
		t.Errorf("Expected orientation %s, got %s", NorthOrientation, rover.Orientation)
	}
	if len(rover.Instructions) != 3 {
		t.Errorf("Expected 3 instructions, got %d", len(rover.Instructions))
	}
	if rover.Plateau.Width != plateau.Width || rover.Plateau.Height != plateau.Height {
		t.Errorf("Plateau not set correctly")
	}
	if rover.AllInstructionsDone {
		t.Errorf("Expected AllInstructionsDone to be false initially")
	}
}

func TestRoverStepAndInstructionProcessing(t *testing.T) {
	plateau := Plateau{Width: 5, Height: 5}
	instructions := []string{"L", "M", "R", "M"}
	rover := NewRover(1, 2, NorthOrientation, instructions, plateau)

	rover.Step() // L
	if rover.Orientation != WestOrientation {
		t.Errorf("Expected orientation %s after L, got %s", WestOrientation, rover.Orientation)
	}

	rover.Step() // M
	if rover.X != 0 || rover.Y != 2 {
		t.Errorf("Expected position (0,2) after M, got (%d,%d)", rover.X, rover.Y)
	}

	rover.Step() // R
	if rover.Orientation != NorthOrientation {
		t.Errorf("Expected orientation %s after R, got %s", NorthOrientation, rover.Orientation)
	}

	rover.Step() // M
	if rover.X != 0 || rover.Y != 3 {
		t.Errorf("Expected position (0,3) after M, got (%d,%d)", rover.X, rover.Y)
	}

	if !rover.AllInstructionsDone {
		t.Errorf("Expected AllInstructionsDone to be true after all steps")
	}
}

func TestRoverBoundaryConditions(t *testing.T) {
	plateau := Plateau{Width: 2, Height: 2}
	rover := NewRover(0, 0, SouthOrientation, []string{"M"}, plateau)
	rover.Step()
	if rover.Y != 0 {
		t.Errorf("Rover moved out of lower boundary")
	}

	rover = NewRover(2, 2, NorthOrientation, []string{"M"}, plateau)
	rover.Step()
	if rover.Y != 2 {
		t.Errorf("Rover moved out of upper boundary")
	}

	rover = NewRover(0, 1, WestOrientation, []string{"M"}, plateau)
	rover.Step()
	if rover.X != 0 {
		t.Errorf("Rover moved out of left boundary")
	}

	rover = NewRover(2, 1, EastOrientation, []string{"M"}, plateau)
	rover.Step()
	if rover.X != 2 {
		t.Errorf("Rover moved out of right boundary")
	}
}

func TestGetCurrentPostionString(t *testing.T) {
	plateau := Plateau{Width: 5, Height: 5}
	rover := NewRover(3, 4, EastOrientation, []string{}, plateau)
	pos := rover.GetCurrentPostionString()
	if pos != "3 4 E" {
		t.Errorf("Expected position string '3 4 E', got '%s'", pos)
	}
}
