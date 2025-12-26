package prompt

import "testing"

func TestInterruptRestores(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{0x03},
	}
	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	_, err := readLineWithInterrupt(ctx)
	if err != ErrInterrupted {
		t.Fatalf("expected ErrInterrupted, got %v", err)
	}
}