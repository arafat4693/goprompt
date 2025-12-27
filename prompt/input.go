package prompt

func AskInput(message string) (string, error) {
	ctx := newDefaultContext()
	defer ctx.restoreTerminal()

	return askInput(ctx, message)
}

func askInput(ctx *Context, message string) (string, error) {
	if message != "" {
		_ = ctx.io.Write(message)
		_ = ctx.io.Write(" ")
	}
	return readLineEditor(ctx, LineEditorOptions{})
}