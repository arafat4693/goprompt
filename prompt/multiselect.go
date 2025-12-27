package prompt

func AskMultiSelect(message string, options []string) ([]string, error) {
	if len(options) == 0 {
		return nil, ErrNoOptions
	}

	ctx := newDefaultContext()
	defer ctx.restoreTerminal()

	return askMultiSelect(ctx, message, options)
}

func askMultiSelect(ctx *Context, message string, options []string) ([]string, error) {
	if err := ctx.enableRawMode(); err != nil {
		return nil, err
	}

	if message != "" {
		_ = ctx.io.WriteLine(message)
	}

	cursor := 0
	selected := make(map[int]bool)

	lines := renderMultiSelect(options, selected, cursor)

	for {
		key, err := readKey(ctx)
		if err != nil {
			return nil, err
		}

		switch key {
		case KeyCtrlC:
			return nil, ErrInterrupted

		case KeyUp:
			if cursor > 0 {
				clearLines(lines)
				cursor--
				lines = renderMultiSelect(options, selected, cursor)
			}

		case KeyDown:
			if cursor < len(options)-1 {
				clearLines(lines)
				cursor++
				lines = renderMultiSelect(options, selected, cursor)
			}

		case KeySpace:
			selected[cursor] = !selected[cursor]
			clearLines(lines)
			lines = renderMultiSelect(options, selected, cursor)

		case KeyEnter:
			clearLines(lines)
			return collectSelections(options, selected), nil
		}
	}
}

func collectSelections(options []string, selected map[int]bool) []string {
	var result []string
	for i, opt := range options {
		if selected[i] {
			result = append(result, opt)
		}
	}
	return result
}