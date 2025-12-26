package prompt

type IO interface {
	ReadLine() (string, error)
	ReadByte() (byte, error)
	WriteLine(text string) error
	Write(text string) error
}