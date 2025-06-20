package lexer

import (
	"regexp"

	"github.com/respectZ/command-parser/token"
)

func CreateLocalNumbers(input string) ([]*token.LocalNumberToken, error) {
	re := regexp.MustCompile(`~[^~]*|\^[^\^]*`)
	matches := re.FindAllString(input, -1)
	result := []*token.LocalNumberToken{}

	for _, match := range matches {
		tok := &token.LocalNumberToken{}
		err := tok.SetValue(match)
		if err != nil {
			return nil, err
		}
		result = append(result, tok)
	}

	return result, nil
}
