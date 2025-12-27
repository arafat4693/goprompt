package prompt

import "bytes"

type LineEditorOptions struct {
	MaskInput bool
	MashChar  rune
}

func readLineEditor(ctx *Context, opts LineEditorOptions) (string, error) {
	if err := ctx.enableRawMode(); err != nil {
		return "", err
	}

	var buf bytes.Buffer

	for {
		b, err := ctx.io.ReadByte()
		if err != nil {
			return "", err
		}

		// Ctrl+C
		if b == 0x03 {
			return "", ErrInterrupted
		}

		// Enter
		if b == '\n' || b == '\r' {
			_ = ctx.io.WriteLine("")
			break
		}

		// Backspace (DEL or BS)
		if b == 0x7f || b == 0x08 {
			if buf.Len() > 0 {
				buf.Truncate(buf.Len() - 1)
				// move cursor back, clear char, move back again
				_ = ctx.io.Write("\b \b")
			}
			continue
		}

		buf.WriteByte(b)

		if opts.MaskInput {
			mask := opts.MashChar
			if mask == 0 {
				mask = '*'
			}
			_ = ctx.io.Write(string(mask))
		} else {
			_ = ctx.io.Write(string(b))
		}
	}

	return buf.String(), nil
}