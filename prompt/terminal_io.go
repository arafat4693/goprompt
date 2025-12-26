package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type TerminalIO struct {
	reader *bufio.Reader
}

func NewTerminalIO() *TerminalIO {
	return &TerminalIO {
		reader: bufio.NewReader(os.Stdin),
	}
}

func (t *TerminalIO) ReadLine() (string, error) {
	text, err := t.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(text, "\r\n"), nil
}

func (t *TerminalIO) ReadByte() (byte, error) {
	return t.reader.ReadByte()
}

func (t *TerminalIO) WriteLine(text string) error {
	_, err := fmt.Fprintln(os.Stdout, text)
	return err
}

func (t *TerminalIO) Write(text string) error {
	_, err := fmt.Fprint(os.Stdout, text)
	return err
}