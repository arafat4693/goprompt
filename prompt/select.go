package prompt

func AskSelect(message string, options []string) (string, error) {
	if len(options) == 0 {
		return "", ErrNoOptions
	}

	ctx := newDefaultContext()
	defer ctx.restoreTerminal()

	return askSelect(ctx, message, options)
}

func askSelect(ctx *Context, message string, options []string) (string, error) {
	if err := ctx.enableRawMode(); err != nil {
		return "", err
	}

	if message != "" {
		_ = ctx.io.WriteLine(message)
	}

	selected := 0
	lines := renderSelect(options, selected)

	for {
		key, err := readKey(ctx)
		if err != nil {
			return "", err
		}

		switch key {
		case KeyCtrlC:
			return "", ErrInterrupted
		case KeyUp:
			if selected > 0 {
				clearLines(lines)
				selected--
				lines = renderSelect(options, selected)
			}
		case KeyDown:
			if selected < len(options)-1 {
				clearLines(lines)
				selected++
				lines = renderSelect(options, selected)
			}
		case KeyEnter:
			clearLines(lines)
			return options[selected], nil
		}
	}
}