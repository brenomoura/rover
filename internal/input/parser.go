package input

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"github.com/brenomoura/rover-project/internal/domain"
)

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) ParseTextFile(filePath string) (*[]domain.Rover, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	r := bufio.NewReader(file)

	var inputs []string

	for {
		input, _, err := r.ReadLine()

		if err != nil {
			break
		}
		inputs = append(inputs, string(input))
	}

	rovers, nil := p.processInputs(inputs)

	return rovers, nil
}

func (p *Parser) processInputs(inputs []string) (*[]domain.Rover, error) {
	plateauInput := inputs[0]
	roversInputs := inputs[1:]

	plateau, err := p.createPlateau(plateauInput)
	if err != nil {
		return nil, err
	}

	var rovers []domain.Rover

	for i := 0; i < len(roversInputs); i += 2 {
		roverPositionString, roverInstructionsStr := roversInputs[i], roversInputs[i+1]
		rover, err := p.createRover(roverPositionString, roverInstructionsStr, *plateau)
		if err != nil {
			return nil, err
		}
		rovers = append(rovers, *rover)
	}

	return &rovers, nil
}

func (p *Parser) createPlateau(plateauCoordStr string) (*domain.Plateau, error) {
	plateauCoord := strings.Split(plateauCoordStr, " ")

	plateauX, err := strconv.Atoi(plateauCoord[0])
	if err != nil {
		return nil, err
	}

	plateauY, err := strconv.Atoi(plateauCoord[1])
	if err != nil {
		return nil, err
	}

	return &domain.Plateau{
		Width:  plateauX,
		Height: plateauY,
	}, nil
}

func (p *Parser) createRover(roverPositionString string, roverInstructionsStr string, plateau domain.Plateau) (*domain.Rover, error) {
	roverPosition := strings.Split(roverPositionString, " ")

	roverXPos, err := strconv.Atoi(roverPosition[0])
	if err != nil {
		return nil, err
	}

	roverYPos, err := strconv.Atoi(roverPosition[1])
	if err != nil {
		return nil, err
	}

	roverOrientation := roverPosition[2]

	roverInstructions := strings.Split(roverInstructionsStr, "")
	rover := domain.NewRover(roverXPos, roverYPos, roverOrientation, roverInstructions, plateau)
	return rover, nil
}
