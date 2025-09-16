package service

import (
	"github.com/brenomoura/rover-project/internal/domain"
	"github.com/brenomoura/rover-project/internal/input"
)

type NavigationService struct {
	Parser *input.Parser
}

func NewNavigationService() *NavigationService {
	return &NavigationService{
		Parser: input.NewParser(),
	}
}

func (s *NavigationService) Navigate(instructions *domain.Instructions) error {

	return nil
}
