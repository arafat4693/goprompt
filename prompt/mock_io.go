package prompt

type MockIO struct {
	Inputs  []string
	Outputs []string
	index   int
}

func (m *MockIO) ReadLine() (string, error) {
	if m.index >= len(m.Inputs) {
		return "", nil
	}
	text := m.Inputs[m.index]
	m.index++
	return text, nil
}

func (m *MockIO) ReadByte() (byte, error) {
	if m.index >= len(m.Inputs) {
		return '\n', nil
	}
	if len(m.Inputs[m.index]) == 0 {
		m.index++
		return '\n', nil
	}
	b := m.Inputs[m.index][0]
	m.Inputs[m.index] = m.Inputs[m.index][1:]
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