package prompt

import "testing"

func TestAskConfirmYes(t *testing.T) {
	io := &MockIO{
		Inputs: []string{"y"},
	}
	ctx := &Context{io: io}

	result, err := askConfirm(ctx, "Confirm?")
	if err != nil {
		t.Fatal(err)
	}
	if !result {
		t.Fatal("expected true")
	}
}