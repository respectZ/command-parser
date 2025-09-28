package token

type StringToken struct {
	Value string   `json:"value"`
	Start uint32   `json:"start"`
	Tags  []string `json:"tags,omitempty"`
}

func (s *StringToken) GetKind() TokenKind {
	return KindString
}

func (s *StringToken) GetValue() any {
	return s.Value
}

func (s *StringToken) GetRawValue() string {
	return s.Value
}

func (s *StringToken) GetStart() uint32 {
	return s.Start
}

func (s *StringToken) SetValue(input string) error {
	s.Value = input
	return nil
}
