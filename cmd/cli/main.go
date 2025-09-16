package cli

import (
	"fmt"

	"github.com/brenomoura/rover-project/internal/input"
	"github.com/brenomoura/rover-project/internal/service"
)

func main() {
	inputService := input.NewParser()
	navigationService := service.NewNavigationService()

	instructions, err := inputService.ParseTextFile("input.txt")
	if err != nil {
		fmt.Println("Error parsing input:", err)
		return
	}

	err = navigationService.Navigate(instructions)
	if err != nil {
		fmt.Println("Error navigating:", err)
		return
	}
}
