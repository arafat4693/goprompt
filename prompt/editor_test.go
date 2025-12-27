package prompt

import "testing"

func TestLineEditorBackspace(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{'a', 'b', 'c', 0x7f, 'd', '\n'},
	}
	ctx := &Context{
		io: io,
		useRaw: false,
	}

	result, err := readLineEditor(ctx, LineEditorOptions{})
	if err != nil {
		t.Fatal(err)
	}

	if result != "abd" {
		t.Fatalf("expected abd, got %q", result)
	}
}

func TestInterruptRestores(t *testing.T) {
	io := &MockIO{
		Bytes: []byte{0x03},
	}
	ctx := &Context{
		io:     io,
		useRaw: false,
	}

	_, err := readLineEditor(ctx, LineEditorOptions{})
	if err != ErrInterrupted {
		t.Fatalf("expected ErrInterrupted, got %v", err)
	}
}