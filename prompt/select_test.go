package prompt

import "testing"

func TestAskSelectDownEnter(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{
			0x1b, '[', 'B', // down
			'\n',          // enter
		},
	}
	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	result, err := askSelect(ctx, "Choose:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}

	if result != "b" {
		t.Fatalf("expected b, got %q", result)
	}
}