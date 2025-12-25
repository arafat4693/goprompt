package prompt

import (
	"fmt"
	"strings"
)

func AskConfirm(message string) (bool, error) {
	for {
		fmt.Print(message)
		fmt.Print(" [y/n]")

		answer, err := AskInput("")
		if err != nil {
			return false, nil
		}

		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		default:
			fmt.Println("Please answer y or n.")
		}
	}
}