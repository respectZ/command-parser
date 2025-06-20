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
		Overloads: [][]command.CommandOverload{},
	}
	tokens, err := lexer.Tokenize(value)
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
		for index, overloadToken := range overload {
			// Check if the rest is optional
			if index >= len(tokens) {
				if !overloadToken.Optional {
					resultError = fmt.Errorf("incomplete command")
					break
				}
				matchOverload = true
				flag = true
				break
			}
			tokenData := tokens[index]
			// Match literal values if specified
			if tokenData.GetType() == token.KindLiteral && len(overloadToken.LiteralValues) > 0 {
				ok := slices.Contains(overloadToken.LiteralValues, tokenData.GetRawValue())
				if !ok {
					flag = false
					break
				}
			}
			// Check if the token type matches and cast if necessary
			if tokenData.GetType() != overloadToken.Token {
				castedToken, err := token.Cast(&tokens, index, overloadToken.Token)
				if err != nil {
					resultError = err
					flag = false
					break
				}
				tokens[index] = castedToken
			}
			// Custom Match
			if overloadToken.Match != nil {
				err := overloadToken.Match(tokens[index])
				if err != nil {
					resultError = err
					flag = false
					break
				}
			}
		}
		// Exceed
		if len(tokens) > len(overload) {
			continue
		}
		// Exact
		if len(tokens) == len(overload) {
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
