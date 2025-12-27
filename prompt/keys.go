package prompt

type Key int

const (
	KeyUnknown Key = iota
	KeyEnter
	KeyCtrlC
	KeyUp
	KeyDown
	KeySpace
)

func readKey(ctx *Context) (Key, error) {
	b, err := ctx.io.ReadByte()
	if err != nil {
		return KeyUnknown, err
	}

	// Ctrl+C
	if b == 0x03 {
		return KeyCtrlC, nil
	}

	// Enter
	if b == '\n' || b == '\r' {
		return KeyEnter, nil
	}

	// Space
	if b == 0x20 {
		return KeySpace, nil
	}

	if b == 0x1b {
		b2, err := ctx.io.ReadByte()
		if err != nil {
			return KeyUnknown, err
		}
		if b2 != '[' {
			return KeyUnknown, nil
		}

		b3, err := ctx.io.ReadByte()
		if err != nil {
			return KeyUnknown, err
		}

		switch b3 {
		case 'A':
			return KeyUp, nil
		case 'B':
			return KeyDown, nil
		}
	}

	return KeyUnknown, nil
}