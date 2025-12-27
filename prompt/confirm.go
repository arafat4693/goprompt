package prompt

import "strings"

func AskConfirm(message string) (bool, error) {
	ctx := newDefaultContext()
	defer ctx.restoreTerminal()

	return askConfirm(ctx, message)
}

func askConfirm(ctx *Context, message string) (bool, error) {
	for {
		ctx.io.Write(message)
		ctx.io.Write(" [y/n] ")

		answer, err := readLineEditor(ctx, LineEditorOptions{})
		if err != nil {
			if err == ErrInterrupted {
				return false, err
			}
			return false, err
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