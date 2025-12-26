package prompt

type IO interface {
	ReadLine() (string, error)
	WriteLine(text string) error
	Write(text string) error
}