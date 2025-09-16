package input

import (
	"github.com/brenomoura/rover-project/internal/domain"
)

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) ParseTextFile(filePath string) (*domain.Instructions, error) {
	plateau := domain.Plateau{}
	rovers := []domain.Rover{}

	return &domain.Instructions{
		Plateau: plateau,
		Rovers:  rovers,
	}, nil
}
