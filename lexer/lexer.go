package lexer

import (
	"fmt"
	"strings"

	"github.com/respectZ/command-parser/token"
)

func Tokenize(input string) ([]token.Token, error) {
	var result []token.Token
	tokens := split(input)
	for index := range tokens {
		tok := tokens[index]
		guess := classifyToken(tok)
		if guess == nil {
			return result, fmt.Errorf("failed to classify token: %s", tok.Value)
		}

		// Local number
		if _, ok := guess.(*token.LocalNumberToken); ok {
			localNumbers, err := CreateLocalNumbers(tok.Value)
			if err != nil {
				return result, err
			}
			for i, localNumber := range localNumbers {
				if i == 0 {
					localNumber.Start = tok.Start
				} else {
					previous := localNumbers[i-1]
					localNumber.Start = previous.Start + uint32(len(previous.GetRawValue()))
				}
				result = append(result, localNumber)
			}
			continue
		}

		// Set value
		if err := guess.SetValue(tok.Value); err != nil {
			result = append(result, &token.StringToken{
				Value: tok.Value,
				Start: tok.Start,
			})
			return result, err
		}

		// Force to RawMessage
		if jsonToken, ok := guess.(*token.JsonToken); ok {
			rawMessageToken := &token.RawMessageToken{}
			if err := rawMessageToken.SetValue(jsonToken.GetRawValue()); err == nil {
				result = append(result, rawMessageToken)
				continue
			}
		}
		// Force to Selector
		// @s [name=ok]
		if args, ok := guess.(*token.MapToken); ok && len(result) >= 2 {
			if selector, ok := result[index-1].(*token.SelectorToken); ok {
				selector.SetArguments(args)
				continue
			}
		}
		result = append(result, guess)
	}
	return result, nil
}

func classifyToken(tok Token) token.Token {
	if len(tok.Value) == 0 {
		return nil
	}
	start := tok.Start
	value := tok.Value
	first := value[0]
	switch {
	case first == '[':
		return &token.MapToken{
			Start: start,
		}
	case first == '{':
		return &token.JsonToken{
			Start: start,
		}
	case first == '@':
		return &token.SelectorToken{
			Start: start,
		}
	case isInt(value):
		return &token.NumberToken{
			Start: start,
		}
	case isFloat(value):
		return &token.FloatToken{
			Start: start,
		}
	case first == '~' && strings.Count(value, "~") <= 3 || first == '^' && strings.Count(value, "^") <= 3:
		return &token.LocalNumberToken{
			Start: start,
		}
	case value == "true" || value == "false":
		return &token.BoolToken{
			Start: start,
		}
	default:
		return &token.StringToken{
			Start: start,
		}
	}
}

var pairs = map[rune]rune{
	'{': '}',
	'[': ']',
	'"': '"',
}

func split(input string) []Token {
	var tokens []Token
	var currentToken string
	pairStack := []rune{}

	for i, char := range input {
		if char == ' ' && len(pairStack) == 0 {
			if currentToken != "" {
				tokens = append(tokens, Token{Value: currentToken, Start: uint32(i - len(currentToken))})
				currentToken = ""
			}
		} else {
			currentToken += string(char)

			// Check if this character closes the current pair
			if len(pairStack) > 0 {
				pair := pairs[pairStack[len(pairStack)-1]]
				if char == pair {
					pairStack = pairStack[:len(pairStack)-1] // pop from stack
					if len(pairStack) == 0 {
						// All pairs are closed, emit token
						tokens = append(tokens, Token{Value: currentToken, Start: uint32(i - len(currentToken) + 1)})
						currentToken = ""
					}
					continue
				}
			}

			// Check if this character opens a new pair
			if _, ok := pairs[char]; ok {
				pairStack = append(pairStack, char) // push to stack
			}
		}
	}

	if currentToken != "" {
		tokens = append(tokens, Token{Value: currentToken, Start: uint32(len(input) - len(currentToken))})
	}
	return tokens
}
