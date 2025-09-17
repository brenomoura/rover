package service

import (
	"fmt"

	"github.com/brenomoura/rover-project/internal/domain"
)

type NavigationService struct{}

func NewNavigationService() *NavigationService {
	return &NavigationService{}
}

func (s *NavigationService) Navigate(rovers []domain.Rover) error {
	for i := range rovers {
		rover := &rovers[i]

		for !rover.AllInstructionsDone {
			rover.Step()
		}

		fmt.Println(rover.GetCurrentPostionString())
	}
	return nil
}
