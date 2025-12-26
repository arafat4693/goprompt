package prompt

import "bytes"

func readLineWithInterrupt(ctx *Context) (string, error) {
	if err := ctx.enableRawMode(); err != nil {
		return "", err
	}

	var buf bytes.Buffer

	for {
		b, err := ctx.io.ReadByte()
		if err != nil {
			return "", err
		}

		// CTRL+C
		if b == 0x03 {
			return "", ErrInterrupted
		}

		// Enter
		if b == '\n' {
			break
		}

		// Ignore CR (Windows)
		if b == '\r' {
			continue
		}

		buf.WriteByte(b)
	}

	return buf.String(), nil
}