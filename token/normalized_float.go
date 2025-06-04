package token

import (
	"fmt"
	"strconv"
)

type NormalizedFloatToken struct {
	Value    float64 `json:"value"`
	RawValue string  `json:"raw_value"`
	Start    uint32  `json:"start"`
}

func (n *NormalizedFloatToken) GetType() TokenType {
	return TokenTypeNormalizedFloat
}

func (n *NormalizedFloatToken) GetValue() any {
	return n.Value
}

func (n *NormalizedFloatToken) GetRawValue() string {
	return n.RawValue
}

func (n *NormalizedFloatToken) GetStart() uint32 {
	return n.Start
}

func (n *NormalizedFloatToken) SetValue(input string) error {
	value, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return fmt.Errorf("not a float")
	}
	if value < 0 || value > 1 {
		return fmt.Errorf("value must be between 0.0 and 1.0")
	}
	n.Value = value
	n.RawValue = input
	return nil
}
