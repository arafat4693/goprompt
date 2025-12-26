package prompt

import "testing"

func TestAskInputInterrupted(t *testing.T) {
	io := &MockIO{
		Inputs: []string{"\x03"},
	}
	ctx := &Context{io: io}

	_, err := askInput(ctx, "Name?")
	if err != ErrInterrupted {
		t.Fatalf("expected ErrInterrupted, go %v", err)
	}
}