package prompt

func AskPassword(message string) (string, error) {
	ctx := newDefaultContext()
	defer ctx.restoreTerminal()

	return askPassword(ctx, message)
}

func askPassword(ctx *Context, message string) (string, error) {
	if message != "" {
		_ = ctx.io.Write(message)
		_ = ctx.io.Write(" ")
	}

	return readLineEditor(ctx, LineEditorOptions{
		MaskInput: true,
		MashChar:  '*',
	})
}