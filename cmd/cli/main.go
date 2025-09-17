package main

import (
	"fmt"
	"os"

	"github.com/brenomoura/rover-project/internal/input"
	"github.com/brenomoura/rover-project/internal/service"
)

func main() {
	var filePath string

	args := os.Args
	if len(args) < 3 || args[1] != "-f" {
		fmt.Println("Usage: command -f <filepath>")
		return
	}
	filePath = args[2]

	inputService := input.NewParser()
	navigationService := service.NewNavigationService()

	rovers, err := inputService.ParseTextFile(filePath)
	if err != nil {
		fmt.Println("Error parsing input:", err)
		return
	}

	err = navigationService.Navigate(*rovers)
	if err != nil {
		fmt.Println("Error navigating:", err)
		return
	}
}
