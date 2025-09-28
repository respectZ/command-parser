package parser

import (
	"fmt"
	"math"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/respectZ/command-parser/command"
	"github.com/respectZ/command-parser/lexer"
	"github.com/respectZ/command-parser/token"
)

func Parse(value string) (*command.CommandResult, error) {
	tokens, err := lexer.Tokenize(value)
	if len(tokens) == 0 {
		return nil, parseErrorNoTokens()
	}
	cmd := tokens[0].GetRawValue()
	cmdData, ok := command.Commands[cmd]
	if !ok {
		return nil, parseErrorCommandNotFound(fmt.Sprintf("command not found: %s", cmd))
	}
	tokens = tokens[1:]
	if err != nil {
		result := &command.CommandResult{
			Name:             "",
			Tokens:           tokens,
			ActiveParamIndex: -1,
		}
		if len(tokens) > 0 {
			result.Name = tokens[0].GetRawValue()
		}
		return result, err
	}
	result, err := matchCommand(cmdData, tokens)
	if result.Name == "" {
		result.Name = cmd
	}
	return result, err
}

func matchCommand(cmd command.Command, tokens []token.Token) (*command.CommandResult, error) {
	result := &command.CommandResult{
		ActiveParamIndex: -1,
	}

	size := len(tokens)
	overloadSize := len(cmd.Overloads)
	// No tokens and no overloads
	if size == 0 && len(cmd.Overloads) == 0 {
		return result, nil
	}
	// Tokens and no overloads
	if size > 0 && overloadSize == 0 {
		return result, parseErrorNoOverload()
	}
	// No tokens and overloads
	if size == 0 && overloadSize > 0 {
		result.Overloads = make([]command.CommandOverloadResult, 0, overloadSize)
		for i, overload := range cmd.Overloads {
			result.Overloads = append(result.Overloads, command.CommandOverloadResult{
				Index:      i,
				Parameters: overload.Parameters,
			})
		}
		result.ActiveParamIndex = 0
		return result, parseErrorIncompleteCommand()
	}

	// Errors levels based on parameter index.
	// -1 means command level errors (e.g. no overload matched).
	// 0 means first parameter errors, and so on.
	resultErrors := map[int]*ParseError{}

	for overloadIndex, overload := range cmd.Overloads {
		// Track if any overload matched, even partially.
		matchOverload := true
		for index, parameter := range overload.Parameters {
			// If overload has more parameters than tokens, check for optionality
			if index >= len(tokens) {
				result.ActiveParamIndex = index
				if !parameter.Optional {
					resultErrors[-1] = parseErrorIncompleteCommand()
				}
				break
			}
			// Check if token type matches parameter type
			tok := tokens[index]
			if tok.GetKind() != parameter.TokenKind {
				if casted, err := token.Cast(&tokens, index, parameter.TokenKind); err != nil {
					if len(result.Overloads) == 0 {
						resultErrors[index] = parseErrorInvalidToken(fmt.Sprintf("expected %v, got %v", parameter.TokenKind, tok.GetKind()), tok)
					}
					matchOverload = false
					break
				} else {
					tokens[index] = casted
				}
			}
			// Now tok is guaranteed to be of the correct type
			tok = tokens[index]
			kind := tok.GetKind()
			// Match literal values if specified
			if str, ok := tok.(*token.StringToken); ok {
				if len(parameter.LiteralValues) > 0 {
					value := str.GetRawValue()
					if !slices.Contains(parameter.LiteralValues, value) {
						if len(result.Overloads) == 0 {
							if index == 0 {
								resultErrors[index] = parseErrorInvalidToken(fmt.Sprintf("expected one of %v, got %s", collectLiteralValues(cmd.Overloads, index), value), tok)
							} else {
								resultErrors[index] = parseErrorInvalidToken(fmt.Sprintf("expected one of %v, got %s", parameter.LiteralValues, value), tok)
							}
						}
						matchOverload = false
						break
					}
				}
				// Lazy workaround for rockide command.
				str.Tags = parameter.Tags
			}
			// Range check for number-like tokens
			if parameter.Range != nil {
				value := math.NaN()
				switch casted := tok.(type) {
				case *token.NumberToken:
					value = float64(casted.Value)
				case *token.FloatToken:
					value = casted.Value
				case *token.LocalNumberToken:
					value = casted.Offset
				case *token.SuffixedNumberToken:
					value = float64(casted.Value)
				case *token.WildacrdIntToken:
					if !casted.IsWildcard() {
						value = float64(casted.Int)
					}
				}
				if math.IsNaN(value) {
					if len(result.Overloads) == 0 {
						resultErrors[index] = parseErrorInvalidToken("cannot range check non-numeric value", tok)
					}
					matchOverload = false
					break
				}
				min := parameter.Range.Min
				max := parameter.Range.Max
				if value < min || value > max {
					if len(result.Overloads) == 0 {
						resultErrors[index] = parseErrorInvalidToken(fmt.Sprintf("value %v out of range [%v, %v]", value, min, max), tok)
					}
					matchOverload = false
					break
				}
			}
			// Custom matcher function
			if parameter.Matcher != nil {
				if err := parameter.Matcher(tok); err != nil {
					if len(result.Overloads) == 0 {
						resultErrors[index] = parseErrorInvalidToken(err.Error(), tok)
					}
					matchOverload = false
					break
				}
			}
			// Chained command or command
			if kind == token.KindChainedCommand || kind == token.KindCommand {
				// Skip check
				matchOverload = false
				rest := tokens[index:]
				tokens := tokens[:index]
				subCmd := &cmd
				if kind == token.KindCommand {
					name := rest[0].GetRawValue()
					c, ok := command.Commands[name]
					if !ok {
						resultErrors[index] = parseErrorCommandNotFound(fmt.Sprintf("command not found: %s", name))
						break
					} else {
						subCmd = &c
						// Remove command token
						tokens = append(tokens, rest[0])
						rest = rest[1:]
						result.Name = name
					}
				}
				res, err := matchCommand(*subCmd, rest)
				result.Tokens = append(tokens, res.Tokens...)
				result.Overloads = res.Overloads
				result.ActiveParamIndex = res.ActiveParamIndex
				if err, ok := err.(*ParseError); ok {
					resultErrors[len(result.Tokens)-1] = err
				}
				if res.Name != "" {
					result.Name = res.Name
				}
			}
		}
		// Exceeding tokens.
		if len(tokens) > len(overload.Parameters) {
			index := len(overload.Parameters) - 1
			if index < 0 {
				continue
			}
			param := overload.Parameters[index]
			// Skip chained command and command
			if param.TokenKind == token.KindChainedCommand || param.TokenKind == token.KindCommand {
				continue
			}
			// Greedy parameter
			if param.Greedy {
				lastToken := tokens[index]
				if _, ok := lastToken.(*token.StringToken); ok {
					result.ActiveParamIndex = index
				}
			} else {
				if len(result.Overloads) == 0 {
					if _, ok := resultErrors[len(tokens)-1]; !ok {
						resultErrors[len(tokens)-1] = parseErrorInvalidToken("too many arguments", tokens[index])
					}
				}
				continue
			}
		}
		if matchOverload {
			// Clear error with same index
			delete(resultErrors, len(tokens)-1)
			result.Overloads = append(result.Overloads, command.CommandOverloadResult{
				Index:      overloadIndex,
				Parameters: overload.Parameters,
			})
		}
	}

	if result.Tokens == nil {
		result.Tokens = tokens
	}

	index := len(result.Tokens) - 1
	err := resultErrors[index]
	if len(result.Overloads) == 0 && err == nil {
		return result, parseErrorNoOverload()
	}
	if err != nil {
		return result, err
	}
	err = resultErrors[-1]
	if err != nil {
		return result, err
	}
	return result, nil
}

func collectLiteralValues(overloads []command.CommandOverload, index int) []string {
	literals := make([]string, 0)
	set := mapset.NewThreadUnsafeSet[string]()
	for _, overload := range overloads {
		if index < len(overload.Parameters) {
			param := overload.Parameters[index]
			if len(param.LiteralValues) > 0 {
				for _, lit := range param.LiteralValues {
					if !set.Contains(lit) {
						set.Add(lit)
						literals = append(literals, lit)
					}
				}
			}
		}
	}
	return literals
}
