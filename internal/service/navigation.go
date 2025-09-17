package service

import (
	"fmt"

	"github.com/brenomoura/rover-project/internal/domain"
)

type NavigationService struct{}

func NewNavigationService() *NavigationService {
	return &NavigationService{}
}

func (s *NavigationService) Navigate(rovers *[]domain.Rover) error {
	for i := range *rovers {
		rover := &(*rovers)[i]
		for j := 0; j < len(rover.Instructions); j++ {
			rover.Step()
			if rover.AllInstructionsDone {
				position := rover.GetCurrentPostionString()
				fmt.Println(position)
				break
			}
		}
	}
	return nil
}
