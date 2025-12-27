package prompt

import "errors"

var (
	ErrInterrupted = errors.New("prompt interrupted")
	ErrNoOptions = errors.New("no options provided")
)