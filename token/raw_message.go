package token

import (
	"encoding/json"
	"fmt"

	"github.com/respectZ/command-parser/types"
)

type RawMessageToken struct {
	Value    types.RawMessage `json:"value"`
	RawValue string           `json:"raw_value"`
	Start    uint32           `json:"start"`
}

var rawMessageKeys = []string{
	"rawtext",
	"score",
	"text",
	"translate",
	"with",
}

func (r *RawMessageToken) GetType() TokenType {
	return TokenTypeRawMessage
}

func (r *RawMessageToken) GetValue() any {
	return r.Value
}

func (r *RawMessageToken) GetRawValue() string {
	return r.RawValue
}

func (r *RawMessageToken) GetStart() uint32 {
	return r.Start
}

func (r *RawMessageToken) SetValue(input string) error {
	if input[0] != '{' {
		return fmt.Errorf("not a json")
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(input), &value); err != nil {
		return err
	}
	for _, k := range rawMessageKeys {
		if _, ok := value[k]; ok {
			var rawMessage types.RawMessage
			if err := json.Unmarshal([]byte(input), &rawMessage); err != nil {
				return err
			}
			r.Value = rawMessage
			r.RawValue = input
			return nil
		}
	}
	return fmt.Errorf("not a raw message")
}
