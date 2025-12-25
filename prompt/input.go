package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AskInput(message string) (string, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print(message)
	fmt.Print(" ")

	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	text = strings.TrimRight(text, "\r\n")
	return text, nil
}