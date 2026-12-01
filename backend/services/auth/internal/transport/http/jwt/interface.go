package jwt

// Service signs tokens and extracts the user ID from verified tokens.
type Service interface {
	Generate(int) (string, error)
	Parse(string) (int, error)
}
