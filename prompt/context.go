package prompt

import "golang.org/x/term"

type Context struct {
	io IO
	termState *term.State
	rawEnabled bool
	useRaw     bool
}

func newDefaultContext() *Context {
	return &Context{
		io: NewTerminalIO(),
		useRaw: true,
	}
}