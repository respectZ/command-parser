package parser

import (
	"fmt"
	"slices"

	"github.com/respectZ/command-parser/command"
	"github.com/respectZ/command-parser/lexer"
	"github.com/respectZ/command-parser/token"
)

func Parse(value string) (*command.CommandResult, error) {
	result := &command.CommandResult{
		Overloads: []command.CommandOverload{},
	}
	tokens, err := lexer.Tokenize(value)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("no tokens found")
	}
	if err != nil {
		result.Tokens = tokens
		return result, err
	}
	commandName := tokens[0].GetRawValue()
	commandData, ok := command.Commands[commandName]
	if !ok {
		return nil, fmt.Errorf("command not found: %s", commandName)
	}

	result.Name = commandName
	tokens = tokens[1:]
	var resultError error
	var matchOverload bool

	for _, overload := range commandData.Overloads {
		flag := true
		for index, parameter := range overload.Parameters {
			// Check if the rest is optional
			if index >= len(tokens) {
				if !parameter.Optional {
					resultError = fmt.Errorf("incomplete command")
					break
				}
				matchOverload = true
				flag = true
				break
			}
			tokenData := tokens[index]
			// Match literal values if specified
			if tokenData.GetType() == token.KindLiteral && len(parameter.LiteralValues) > 0 {
				ok := slices.Contains(parameter.LiteralValues, tokenData.GetRawValue())
				if !ok {
					flag = false
					break
				}
			}
			// Check if the token type matches and cast if necessary
			if tokenData.GetType() != parameter.TokenKind {
				castedToken, err := token.Cast(&tokens, index, parameter.TokenKind)
				if err != nil {
					resultError = err
					flag = false
					break
				}
				tokens[index] = castedToken
			}
			// Custom Match
			if parameter.Match != nil {
				err := parameter.Match(tokens[index])
				if err != nil {
					resultError = err
					flag = false
					break
				}
			}
		}
		// Exceed
		if len(tokens) > len(overload.Parameters) {
			continue
		}
		// Exact
		if len(tokens) == len(overload.Parameters) {
			matchOverload = true
		}
		if flag {
			result.Overloads = append(result.Overloads, overload)
		}
	}

	result.Tokens = tokens
	if !matchOverload {
		return result, fmt.Errorf("no matching overload")
	}
	if len(result.Overloads) > 0 {
		resultError = nil
	}
	return result, resultError
}
