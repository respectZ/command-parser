package token

import (
	"fmt"
	"strconv"
)

type SuffixedNumberToken struct {
	Value    int    `json:"value"`
	RawValue string `json:"raw_value"`
	Start    uint32 `json:"start"`
	Suffix   string `json:"suffix"`
}

func (s *SuffixedNumberToken) GetKind() TokenKind {
	return KindSuffixedNumber
}

func (s *SuffixedNumberToken) GetValue() any {
	return s.Value
}

func (s *SuffixedNumberToken) GetRawValue() string {
	return s.RawValue
}

func (s *SuffixedNumberToken) GetStart() uint32 {
	return s.Start
}

func (s *SuffixedNumberToken) SetValue(input string) error {
	// Find the position where the numeric part ends and the suffix begins
	var i int
	for i = range len(input) {
		if input[i] < '0' || input[i] > '9' {
			break
		}
	}

	if i == 0 {
		return fmt.Errorf("invalid suffixed number: %s", input)
	}
	valuePart := input[:i]
	suffixPart := input[i:]
	value, err := strconv.Atoi(valuePart)
	if err != nil {
		return err
	}
	s.Value = value
	s.RawValue = input
	s.Suffix = suffixPart
	return nil
}

func (s *SuffixedNumberToken) GetSuffix() string {
	return s.Suffix
}
