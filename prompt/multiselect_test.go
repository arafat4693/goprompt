package prompt

import "testing"

func TestAskMultiSelectToggleAndEnter(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{
			0x20,           // space (select first)
			0x1b, '[', 'B', // down
			0x20, // space (select second)
			'\n', // enter
		},
	}

	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	result, err := askMultiSelect(ctx, "Choose:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 2 || result[0] != "a" || result[1] != "b" {
		t.Fatalf("unexpected result: %#v", result)
	}
}
