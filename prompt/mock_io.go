package prompt

type MockIO struct {
	Bytes   []byte
	Outputs []string
	index   int
}

func (m *MockIO) ReadLine() (string, error) {
	start := m.index

	for {
		if m.index >= len(m.Bytes) {
			break
		}
		if m.Bytes[m.index] == '\n' {
			break
		}
		m.index++
	}

	line := string(m.Bytes[start:m.index])

	if m.index < len(m.Bytes) && m.Bytes[m.index] == '\n' {
		m.index++
	}

	return line, nil
}

func (m *MockIO) ReadByte() (byte, error) {
	if m.index >= len(m.Bytes) {
		return '\n', nil
	}

	b := m.Bytes[m.index]
	m.index++
	return b, nil
}

func (m *MockIO) Write(text string) error {
	m.Outputs = append(m.Outputs, text)
	return nil
}

func (m *MockIO) WriteLine(text string) error {
	m.Outputs = append(m.Outputs, text+"\n")
	return nil
}