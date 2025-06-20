package token

import (
	"fmt"
	"slices"
	"strconv"
)

func Cast(tokens *[]Token, index int, tokenType TokenType) (Token, error) {
	current := (*tokens)[index]
	switch tokenType {
	// Position
	case TokenTypePosition:
		if index+2 >= len(*tokens) {
			return nil, fmt.Errorf("not enough args for position")
		}
		a, b, c := current, (*tokens)[index+1], (*tokens)[index+2]
		tok, err := ToPosition(a, b, c)
		if err == nil {
			*tokens = slices.Delete(*tokens, index, index+2)
			return tok, nil
		}
		return nil, err
	// + Float
	case TokenTypePositiveFloat:
		switch current.GetType() {
		case TokenTypeNumber:
			fallthrough
		case TokenTypeFloat:
			tok := &PositiveFloatToken{
				Start: current.GetStart(),
			}
			err := tok.SetValue(current.GetRawValue())
			return tok, err
		}
	// Float
	case TokenTypeFloat:
		switch current.GetType() {
		case TokenTypeNumber:
			intValue, _ := strconv.Atoi(current.GetRawValue())
			return &NumberToken{
				Value:    intValue,
				RawValue: current.GetRawValue(),
				Start:    current.GetStart(),
			}, nil
		}
	}
	return nil, fmt.Errorf("cannot cast token from %v to %v", current.GetType(), tokenType)
}

func ToPosition(a, b, c Token) (*PositionToken, error) {
	typeA, typeB, typeC := a.GetType(), b.GetType(), c.GetType()
	flag := !some([]TokenType{typeA, typeB, typeC}, func(tokType TokenType) bool {
		return tokType != TokenTypeNumber && tokType != TokenTypeFloat && tokType != TokenTypeLocalNumber
	})
	if !flag {
		return nil, fmt.Errorf("cannot cast to position")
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
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		y = &LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	if loc, ok := c.(*LocalNumberToken); ok {
		z = loc
	} else {
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		z = &LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	// TODO: ensure the start correct since the spacebar might lost in process
	position := &PositionToken{
		Start: a.GetStart(),
		Value: &Vector3Position{
			X: x,
			Y: y,
			Z: z,
		},
		RawValue: fmt.Sprintf("%s%s%s", a.GetRawValue(), b.GetRawValue(), c.GetRawValue()),
	}
	return position, nil
}

func some[T any](slice []T, predicate func(T) bool) bool {
	for _, item := range slice {
		if predicate(item) {
			return true
		}
	}
	return false
}
