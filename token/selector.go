package token

import (
	"fmt"
	"strings"
)

type SelectorToken struct {
	Value     string    `json:"value"`
	Start     uint32    `json:"start"`
	Selector  string    `json:"selector"`
	Arguments *MapToken `json:"arguments"`
}

// TODO: Handle scores={} and hasitem={}

var selectors = []string{
	"@p",
	"@a",
	"@r",
	"@s",
	"@e",
	"@initiator",
}

func (s *SelectorToken) GetType() TokenType {
	return TokenTypeSelector
}

func (s *SelectorToken) GetValue() any {
	return s.Value
}

func (s *SelectorToken) GetRawValue() string {
	return s.Value
}

func (s *SelectorToken) GetStart() uint32 {
	return s.Start
}

func (s *SelectorToken) SetValue(input string) error {
	for _, selector := range selectors {
		if strings.HasPrefix(input, selector) {
			s.Value = input
			s.SetSelector(selector)
			args := input[len(selector):]
			if len(args) > 0 {
				syn := &MapToken{
					Start: uint32(len(input)-len(args)) + s.Start,
				}
				if err := syn.SetValue(args); err == nil {
					s.SetArguments(syn)
				}
			}
			return nil
		}
	}
	return fmt.Errorf("not a selector")
}

func (s *SelectorToken) GetSelector() string {
	return s.Selector
}

func (s *SelectorToken) GetArguments() *MapToken {
	return s.Arguments
}

func (s *SelectorToken) SetSelector(selector string) {
	s.Selector = selector
}

func (s *SelectorToken) SetArguments(arguments *MapToken) {
	s.Arguments = arguments
	s.Value = s.GetSelector() + arguments.GetRawValue()
}
