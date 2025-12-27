package main

import (
	"fmt"

	"github.com/arafat4693/goprompt/prompt"
)

func main() {
	name, _ := prompt.AskInput("What is your name?")
	admin, _ := prompt.AskConfirm("Are you an admin?")
	password, _ := prompt.AskPassword("Password:")
	environment, _ := prompt.AskSelect("Choose environment:", []string{"dev", "staging", "prod"})
	environments, _ := prompt.AskMultiSelect("Choose environments:", []string{"dev", "staging", "prod", "other"})

	fmt.Println("Name:", name)
	fmt.Println("Admin:", admin)
	fmt.Println("Password:", password)
	fmt.Println("Environment:", environment)
	fmt.Println("Environments:", environments)
}