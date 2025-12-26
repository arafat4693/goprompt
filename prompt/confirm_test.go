package prompt

import "testing"

func TestAskConfirmYes(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{'y'},
	}
	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	result, err := askConfirm(ctx, "Confirm?")
	if err != nil {
		t.Fatal(err)
	}
	if !result {
		t.Fatal("expected true")
	}
}