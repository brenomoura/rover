package integration_test

import (
	"testing"

	"github.com/brenomoura/rover-project/internal/domain"
	"github.com/brenomoura/rover-project/internal/service"
)

func TestNavigationService(t *testing.T) {
	t.Run("should execute instructions for multiple rovers", func(t *testing.T) {
		rover1 := domain.Rover{
			X:            1,
			Y:            2,
			Orientation:  "N",
			Instructions: []string{"L", "M", "L", "M", "L", "M", "L", "M", "M"},
			Plateau: domain.Plateau{
				Height: 5,
				Width:  5,
			},
			AllInstructionsDone: false,
		}
		rover2 := domain.Rover{
			X:            3,
			Y:            3,
			Orientation:  "E",
			Instructions: []string{"M", "M", "R", "M", "M", "R", "M", "R", "R", "M"},
			Plateau: domain.Plateau{
				Height: 5,
				Width:  5,
			},
			AllInstructionsDone: false,
		}
		rovers := []domain.Rover{rover1, rover2}
		ns := service.NewNavigationService()

		err := ns.Navigate(&rovers)

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if !rovers[0].AllInstructionsDone {
			t.Errorf("expected rover1 AllInstructionsDone to be true")
		}
		if !rovers[1].AllInstructionsDone {
			t.Errorf("expected rover2 AllInstructionsDone to be true")
		}

		if rovers[0].GetCurrentPostionString() != "1 3 N" {
			t.Errorf("expected rover1 position to be '1 3 N', got '%s'", rovers[0].GetCurrentPostionString())
		}
		if rovers[1].GetCurrentPostionString() != "5 1 E" {
			t.Errorf("expected rover2 position to be '5 1 E', got '%s'", rovers[1].GetCurrentPostionString())
		}
	})
}
