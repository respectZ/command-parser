package token

import (
	"fmt"
	"strconv"
)

type FloatToken struct {
	Value    float64 `json:"value"`
	RawValue string  `json:"raw_value"`
	Start    uint32  `json:"start"`
}

func (f *FloatToken) GetType() TokenType {
	return TokenTypeFloat
}

func (f *FloatToken) GetValue() any {
	return f.Value
}

func (f *FloatToken) GetRawValue() string {
	return f.RawValue
}

func (f *FloatToken) GetStart() uint32 {
	return f.Start
}

func (f *FloatToken) SetValue(input string) error {
	value, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return fmt.Errorf("not a float")
	}
	f.Value = value
	f.RawValue = input
	return nil
}
