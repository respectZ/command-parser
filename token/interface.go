package token

type Token interface {
	GetType() TokenType
	GetValue() any
	GetRawValue() string
	GetStart() uint32
	SetValue(string) error
}
