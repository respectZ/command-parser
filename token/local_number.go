package token

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
)

type LocalNumberToken struct {
	Value      string  `json:"value"`
	Offset     float64 `json:"offset"`
	Annotation string  `json:"annotation"`
	Start      uint32  `json:"start"`
}

func (l *LocalNumberToken) GetType() TokenType {
	return TokenTypeLocalNumber
}

func (l *LocalNumberToken) GetValue() any {
	return l.Value
}

func (l *LocalNumberToken) GetRawValue() string {
	return l.Value
}

func (l *LocalNumberToken) GetStart() uint32 {
	return l.Start
}

func (l *LocalNumberToken) SetValue(input string) error {
	if input[0] == '.' {
		return fmt.Errorf("cannot start with a dot")
	}
	re := regexp.MustCompile(`^([~\^])(-?(\d+)?(\.\d+)?)?$|^(-?\d+(\.\d+)?)$`)
	matches := re.FindAllStringSubmatch(input, -1)
	log.Println(matches, len(matches))
	if len(matches) == 0 {
		return fmt.Errorf("not a valid local number")
	}
	if len(matches) > 1 {
		next := matches[1][0][0]
		if next == '^' || next == '~' {
			return fmt.Errorf("not a valid local number")
		}
	}
	annotation, offsetStr := matches[0][2], matches[0][3]
	offset, _ := strconv.ParseFloat(offsetStr, 64)
	l.Annotation = annotation
	l.Offset = offset
	l.Value = input
	return nil
}

func (l *LocalNumberToken) GetOffset() float64 {
	return l.Offset
}
