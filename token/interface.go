package token

type Token interface {
	GetKind() TokenKind
	GetValue() any
	GetRawValue() string
	GetStart() uint32
	SetValue(string) error
}
