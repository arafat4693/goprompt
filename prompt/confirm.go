package prompt

import "strings"

func AskConfirm(message string) (bool, error) {
	ctx := newDefaultContext()
	return askConfirm(ctx, message)
}

func askConfirm(ctx *Context, message string) (bool, error) {
	for {
		ctx.io.Write(message)
		ctx.io.Write(" [y/n] ")

		answer, err := ctx.io.ReadLine()
		if err != nil {
			return false, nil
		}

		switch strings.ToLower(strings.TrimSpace(answer)) {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		default:
			ctx.io.WriteLine("Please answer y or n.")
		}
	}
}