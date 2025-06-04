package token

import "strconv"

type NumberToken struct {
	Value    int    `json:"value"`
	RawValue string `json:"raw_value"`
	Start    uint32 `json:"start"`
}

func (n *NumberToken) GetType() TokenType {
	return TokenTypeNumber
}

func (n *NumberToken) GetValue() any {
	return n.Value
}

func (n *NumberToken) GetRawValue() string {
	return n.RawValue
}

func (n *NumberToken) GetStart() uint32 {
	return n.Start
}

func (n *NumberToken) SetValue(input string) error {
	value, err := strconv.Atoi(input)
	if err != nil {
		return err
	}
	n.Value = value
	n.RawValue = input
	return nil
}
