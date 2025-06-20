package lexer

import (
	"fmt"
	"log"
	"strings"

	"github.com/respectZ/command-parser/token"
)

func Tokenize(input string) ([]token.Token, error) {
	var result []token.Token
	tokens := split(input)
	log.Printf("Tokens: %+v\n", tokens)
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
		return &token.LiteralToken{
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
	var pair rune
	var pairCounter uint8
	pair = 0
	for i, char := range input {
		if char == ' ' && pair == 0 {
			if currentToken != "" {
				tokens = append(tokens, Token{Value: currentToken, Start: uint32(i - len(currentToken))})
				currentToken = ""
			}
		} else {
			currentToken += string(char)
			if pair != 0 && pair == char {
				pairCounter++
			}
			if pairs[pair] == char {
				pairCounter--
				if pairCounter == 0 {
					pair = 0
					pairCounter = 0
					tokens = append(tokens, Token{Value: currentToken, Start: uint32(i - len(currentToken) + 1)})
					currentToken = ""
				}
			} else if pair == 0 && len(currentToken) == 1 {
				for k := range pairs {
					if k == char {
						pair = char
						pairCounter = 1
						break
					}
				}
			}
		}
	}
	if currentToken != "" {
		tokens = append(tokens, Token{Value: currentToken, Start: uint32(len(input) - len(currentToken))})
	}
	return tokens
}
