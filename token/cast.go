package token

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Cast(tokens *[]Token, index int, kind TokenKind) (Token, error) {
	current := (*tokens)[index]
	switch kind {
	// Position
	case KindPosition:
		if index+2 >= len(*tokens) {
			return nil, &CastError{From: current.GetKind(), To: kind}
		}
		a, b, c := current, (*tokens)[index+1], (*tokens)[index+2]
		tok, err := ToPosition(a, b, c)
		if err == nil {
			*tokens = slices.Delete(*tokens, index, index+2)
			return tok, nil
		}
		return nil, err
	// Local Number
	case KindLocalNumber:
		switch current.GetKind() {
		case KindNumber, KindFloat:
			value := current.GetRawValue()
			offset, _ := strconv.ParseFloat(value, 64)
			return &LocalNumberToken{
				Value:  value,
				Start:  current.GetStart(),
				Offset: offset,
			}, nil
		}
	// Suffixed Number
	case KindSuffixedNumber:
		switch current.GetKind() {
		case KindString:
			value := current.GetRawValue()
			suffixed := &SuffixedNumberToken{
				Start: current.GetStart(),
			}
			err := suffixed.SetValue(value)
			if err != nil {
				return nil, err
			}
			return suffixed, nil
		}
	// Wildcard Int
	case KindWildcardInt:
		switch current.GetKind() {
		case KindNumber:
			fallthrough
		case KindString:
			value := current.GetRawValue()
			wildcard := &WildacrdIntToken{
				Start: current.GetStart(),
			}
			err := wildcard.SetValue(value)
			if err != nil {
				return nil, err
			}
			return wildcard, nil
		}
	// Range
	case KindRange:
		if current.GetKind() == KindString {
			value := current.GetRawValue()
			ranged := &RangeToken{
				Start: current.GetStart(),
			}
			err := ranged.SetValue(value)
			if err != nil {
				return nil, err
			}
			return ranged, nil
		}
	// Chained Command
	case KindChainedCommand:
		if current.GetKind() == KindString {
			value := current.GetRawValue()
			chained := &ChainedCommandToken{
				Start: current.GetStart(),
			}
			err := chained.SetValue(value)
			if err != nil {
				return nil, err
			}
			return chained, nil
		}
	// Kind Command
	case KindCommand:
		if current.GetKind() == KindString {
			value := current.GetRawValue()
			command := &CommandToken{
				Start: current.GetStart(),
			}
			err := command.SetValue(value)
			if err != nil {
				return nil, err
			}
			return command, nil
		}
	// From chained command to string
	case KindString:
		switch current.GetKind() {
		case KindChainedCommand:
			fallthrough
		case KindCommand:
			value := current.GetRawValue()
			return &StringToken{
				Value: value,
				Start: current.GetStart(),
			}, nil
		}
	// Float
	case KindFloat:
		switch current.GetKind() {
		case KindNumber:
			floatValue, _ := strconv.ParseFloat(current.GetRawValue(), 64)
			return &FloatToken{
				Value:    floatValue,
				RawValue: current.GetRawValue(),
				Start:    current.GetStart(),
			}, nil
		}
		// Selector
	case KindSelector:
		// String as player name
		if current.GetKind() == KindString {
			value := current.GetRawValue()
			selector := &SelectorToken{
				Value: value,
				Start: current.GetStart(),
			}
			return selector, nil
		}
	}
	return nil, &CastError{From: current.GetKind(), To: kind}
}

func ToPosition(a, b, c Token) (*PositionToken, error) {
	typeA, typeB, typeC := a.GetKind(), b.GetKind(), c.GetKind()
	flag := !slices.ContainsFunc([]TokenKind{typeA, typeB, typeC}, func(tokType TokenKind) bool {
		return tokType != KindNumber && tokType != KindFloat && tokType != KindLocalNumber
	})
	if !flag {
		return nil, &CastError{From: typeA, To: KindPosition}
	}
	var x, y, z *LocalNumberToken
	if loc, ok := a.(*LocalNumberToken); ok {
		x = loc
	} else {
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		x = &LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	if loc, ok := b.(*LocalNumberToken); ok {
		y = loc
	} else {
		value := b.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		y = &LocalNumberToken{
			Value:  value,
			Start:  b.GetStart(),
			Offset: offset,
		}
	}
	if loc, ok := c.(*LocalNumberToken); ok {
		z = loc
	} else {
		value := c.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		z = &LocalNumberToken{
			Value:  value,
			Start:  c.GetStart(),
			Offset: offset,
		}
	}
	s1 := b.GetStart() - a.GetStart() - 1
	s2 := c.GetStart() - b.GetStart() - 1
	position := &PositionToken{
		Start: a.GetStart(),
		Value: &Vector3Position{
			X: x,
			Y: y,
			Z: z,
		},
		RawValue: fmt.Sprintf("%s%s%s%s%s", a.GetRawValue(), strings.Repeat(" ", int(s1)), b.GetRawValue(), strings.Repeat(" ", int(s2)), c.GetRawValue()),
	}
	return position, nil
}

type CastError struct {
	From TokenKind
	To   TokenKind
}

func (e *CastError) Error() string {
	return fmt.Sprintf("expected %v, got %v", e.To, e.From)
}
