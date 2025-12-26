package prompt

type Context struct {
	io IO
}

func newDefaultContext() *Context {
	return &Context{
		io: NewTerminalIO(),
	}
}