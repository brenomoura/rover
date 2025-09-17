package domain

import (
	"fmt"
	"slices"
)

var (
	NorthOrientation = "N"
	EastOrientation  = "E"
	SouthOrientation = "S"
	WestOrientation  = "W"
	Orientations     = []string{NorthOrientation, EastOrientation, SouthOrientation, WestOrientation}

	LeftDirection    = "L"
	RightDirection   = "R"
	StaticDirections = []string{LeftDirection, RightDirection}

	MoveFowardDirection = "M"
	DynamicDirections   = []string{MoveFowardDirection}
)

type Rover struct {
	X                       int
	Y                       int
	Orientation             string
	Instructions            []string
	Plateau                 Plateau
	currentInstructionIndex int
	AllInstructionsDone     bool
}

func NewRover(x, y int, orientation string, instructions []string, plateau Plateau) *Rover {
	return &Rover{
		X:                       x,
		Y:                       y,
		Orientation:             orientation,
		Instructions:            instructions,
		Plateau:                 plateau,
		currentInstructionIndex: 0,
		AllInstructionsDone:     false,
	}
}

func (r *Rover) Step() {
	if r.currentInstructionIndex < len(r.Instructions) {
		instruction := r.Instructions[r.currentInstructionIndex]
		r.processInstruction(instruction)
		r.currentInstructionIndex++
		if r.currentInstructionIndex >= len(r.Instructions) {
			r.AllInstructionsDone = true
		}
	}
}

func (r *Rover) processInstruction(instruction string) {
	switch {
	case slices.Contains(StaticDirections, instruction):
		r.processStaticDirectionInstruction(instruction)
	case slices.Contains(DynamicDirections, instruction):
		r.processDynamicDirectionInstruction(instruction)
	}
}

func (r *Rover) processStaticDirectionInstruction(staticDirection string) {
	orientationIndexMap := make(map[string]int)
	for index, value := range Orientations {
		orientationIndexMap[value] = index
	}

	currentOrientationIndex := orientationIndexMap[r.Orientation]

	switch staticDirection {
	case LeftDirection:
		newOrientationIndex := (currentOrientationIndex - 1 + len(Orientations)) % len(Orientations)
		newOrientation := Orientations[newOrientationIndex]
		// println(r.X)
		// println(r.Y)
		// println(r.Y)
		// println(newOrientation)
		r.Orientation = newOrientation
	case RightDirection:
		newOrientationIndex := (currentOrientationIndex + 1) % len(Orientations)
		newOrientation := Orientations[newOrientationIndex]
		r.Orientation = newOrientation
	}
}

func (r *Rover) processDynamicDirectionInstruction(_ string) {
	switch r.Orientation {
	case NorthOrientation:
		if r.Y < r.Plateau.Height {
			r.Y++
		}
	case EastOrientation:
		if r.X < r.Plateau.Width {
			r.X++
		}
	case SouthOrientation:
		if r.Y > 0 {
			r.Y--
		}
	case WestOrientation:
		if r.X > 0 {
			r.X--
		}
	}
}

func (r *Rover) GetCurrentPostionString() string {
	return fmt.Sprintf("%d %d %s", r.X, r.Y, r.Orientation)
}
