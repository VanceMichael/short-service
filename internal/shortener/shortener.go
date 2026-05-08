package shortener

type Generator interface {
	Generate(input string) (string, error)
}
