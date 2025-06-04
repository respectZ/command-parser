package token

type LiteralToken struct {
	Value string `json:"value"`
	Start uint32 `json:"start"`
}

func (l *LiteralToken) GetType() TokenType {
	return TokenTypeLiteral
}

func (l *LiteralToken) GetValue() any {
	return l.Value
}

func (l *LiteralToken) GetRawValue() string {
	return l.Value
}

func (l *LiteralToken) GetStart() uint32 {
	return l.Start
}

func (l *LiteralToken) SetValue(input string) error {
	l.Value = input
	return nil
}
