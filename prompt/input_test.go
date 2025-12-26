package prompt

import "testing"

func TestAskInputInterrupted(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{0x03},
	}
	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	_, err := askInput(ctx, "Name?")
	if err != ErrInterrupted {
		t.Fatalf("expected ErrInterrupted, got %v", err)
	}
}