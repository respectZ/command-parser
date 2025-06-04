package token

import (
	"fmt"
	"strconv"
)

type PositiveFloatToken struct {
	Value    float64 `json:"value"`
	RawValue string  `json:"raw_value"`
	Start    uint32  `json:"start"`
}

func (p *PositiveFloatToken) GetType() TokenType {
	return TokenTypePositiveFloat
}

func (p *PositiveFloatToken) GetValue() any {
	return p.Value
}

func (p *PositiveFloatToken) GetRawValue() string {
	return p.RawValue
}

func (p *PositiveFloatToken) GetStart() uint32 {
	return p.Start
}

func (p *PositiveFloatToken) SetValue(input string) error {
	value, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return fmt.Errorf("not a float")
	}
	if value < 0 {
		return fmt.Errorf("value must be positive")
	}
	p.Value = value
	p.RawValue = input
	return nil
}
