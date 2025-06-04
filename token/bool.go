package token

import (
	"fmt"
	"strconv"
)

type BoolToken struct {
	Value bool   `json:"value"`
	Start uint32 `json:"start"`
}

func (b *BoolToken) GetType() TokenType {
	return TokenTypeBool
}

func (b *BoolToken) GetValue() any {
	return b.Value
}

func (b *BoolToken) GetRawValue() string {
	return strconv.FormatBool(b.Value)
}

func (b *BoolToken) GetStart() uint32 {
	return b.Start
}

func (b *BoolToken) SetValue(input string) error {
	if input == "true" {
		b.Value = true
	} else if input == "false" {
		b.Value = false
	} else {
		return fmt.Errorf("not a boolean")
	}
	return nil
}
