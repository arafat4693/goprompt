package prompt

import "testing"

func TestAskPasswordMaskedInput(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{'s', 'e', 'c', 'r', 'e', 't', '\n'},
	}
	ctx := &Context{
		io: io,
		useRaw: false,
	}

	result, err := askPassword(ctx, "Password:")
	if err != nil {
		t.Fatal(err)
	}

	if result != "secret" {
		t.Fatalf("expected secret, got %q", result)
	}

	if len(io.Outputs) == 0 {
		t.Fatal("expected output")
	}
}