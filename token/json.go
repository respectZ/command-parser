package token

import (
	"encoding/json"
	"fmt"
)

type JsonToken struct {
	Value    map[string]any `json:"value"`
	RawValue string         `json:"raw_value"`
	Start    uint32         `json:"start"`
}

func (j *JsonToken) GetType() TokenType {
	return TokenTypeJson
}

func (j *JsonToken) GetValue() any {
	return j.Value
}

func (j *JsonToken) GetRawValue() string {
	return j.RawValue
}

func (j *JsonToken) GetStart() uint32 {
	return j.Start
}

func (j *JsonToken) SetValue(input string) error {
	if input[0] != '{' {
		return fmt.Errorf("not a json")
	}
	var value map[string]any
	err := json.Unmarshal([]byte(input), &value)
	if err != nil {
		return fmt.Errorf("not a json")
	}
	j.Value = value
	j.RawValue = input
	return nil
}
