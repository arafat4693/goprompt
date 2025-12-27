package prompt

import "fmt"

func renderSelect(options []string, selected int) int {
	for i, opt := range options {
		prefix := " "
		if i == selected {
			prefix = "> "
		}
		fmt.Println(prefix + opt)
	}
	return len(options)
}

func renderMultiSelect(options []string, selected map[int]bool, cursor int) int {
	for i, opt := range options {
		prefix := "  "
		if i == cursor {
			prefix = "> "
		}

		box := "[ ]"
		if selected[i] {
			box = "[x]"
		}

		fmt.Println(prefix + box + " " + opt)
	}
	return len(options)
}

func clearLines(n int) {
	for range n {
		fmt.Print("\033[1A") // move up
		fmt.Print("\033[2K") // clear line
	}
}