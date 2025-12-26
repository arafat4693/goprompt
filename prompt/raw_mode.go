package prompt

import (
	"os"

	"golang.org/x/term"
)

func (c *Context) enableRawMode() error {
	if !c.useRaw {
		return nil
	}
	
	if c.rawEnabled {
		return nil
	}

	state, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return err
	}

	c.termState = state
	c.rawEnabled = true
	return nil
}

func (c *Context) restoreTerminal() error {
	if !c.rawEnabled || c.termState == nil {
		return nil
	}

	err := term.Restore(int(os.Stdin.Fd()), c.termState)
	c.rawEnabled = false
	c.termState = nil
	return err
}