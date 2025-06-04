package token

import (
	"fmt"
	"regexp"
	"strings"
)

type MapToken struct {
	Value    map[string]string `json:"value"`
	RawValue string            `json:"raw_value"`
	Start    uint32            `json:"start"`
}

// TODO: Handle scores={} and hasitem={}

var re = regexp.MustCompile(`([^=,\[\]]+)=([^,\[\]]+)?`)

func (m *MapToken) GetType() TokenType {
	return TokenTypeMap
}

func (m *MapToken) GetValue() any {
	return m.Value
}

func (m *MapToken) GetRawValue() string {
	return m.RawValue
}

func (m *MapToken) GetStart() uint32 {
	return m.Start
}

func (m *MapToken) SetValue(input string) error {
	value, err := m.Parse(input)
	if err != nil || len(value) == 0 {
		return err
	}
	m.Value = value
	m.RawValue = input
	return nil
}

func (m *MapToken) Parse(input string) (map[string]string, error) {
	if !strings.HasPrefix(input, "[") || !strings.HasSuffix(input, "]") {
		return nil, fmt.Errorf("input must start with '[' and end with ']'")
	}
	var result = make(map[string]string)

	matches := re.FindAllStringSubmatch(input, -1)
	if len(matches) == 0 {
		return nil, nil
	}

	for _, match := range matches {
		result[match[1]] = match[2]
	}

	return result, nil
}
