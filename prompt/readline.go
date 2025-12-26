package prompt

import "bytes"

func readLineWithInterrupt(io IO) (string, error) {
	var buf bytes.Buffer

	for {
		b, err := io.ReadByte()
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