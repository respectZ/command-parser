package parser

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/rockide/command_parser/token"
)

func castToken(tokens *[]token.Token, index int, tokenType token.TokenType) (token.Token, error) {
	current := (*tokens)[index]
	switch tokenType {
	case token.TokenTypePosition:
		if index+2 >= len(*tokens) {
			return nil, fmt.Errorf("not enough args for position")
		}
		a, b, c := current, (*tokens)[index+1], (*tokens)[index+2]
		tok, err := castToPosition(a, b, c)
		if err == nil {
			*tokens = slices.Delete(*tokens, index, index+2)
			return tok, nil
		}
		return nil, err
	case token.TokenTypePositiveFloat:
		switch current.GetType() {
		case token.TokenTypeNumber:
			fallthrough
		case token.TokenTypeFloat:
			tok := &token.PositiveFloatToken{
				Start: current.GetStart(),
			}
			err := tok.SetValue(current.GetRawValue())
			return tok, err
		}
	// To float
	case token.TokenTypeFloat:
		switch current.GetType() {
		case token.TokenTypeNumber:
			intValue, _ := strconv.Atoi(current.GetRawValue())
			return &token.NumberToken{
				Value:    intValue,
				RawValue: current.GetRawValue(),
				Start:    current.GetStart(),
			}, nil
		}
	}
	return nil, fmt.Errorf("cannot cast token from %v to %v", current.GetType(), tokenType)
}

func castToPosition(a, b, c token.Token) (*token.PositionToken, error) {
	typeA, typeB, typeC := a.GetType(), b.GetType(), c.GetType()
	flag := !some([]token.TokenType{typeA, typeB, typeC}, func(tokType token.TokenType) bool {
		return tokType != token.TokenTypeNumber && tokType != token.TokenTypeFloat && tokType != token.TokenTypeLocalNumber
	})
	if !flag {
		return nil, fmt.Errorf("cannot cast to position")
	}
	var x, y, z *token.LocalNumberToken
	if loc, ok := a.(*token.LocalNumberToken); ok {
		x = loc
	} else {
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		x = &token.LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	if loc, ok := b.(*token.LocalNumberToken); ok {
		y = loc
	} else {
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		y = &token.LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	if loc, ok := c.(*token.LocalNumberToken); ok {
		z = loc
	} else {
		value := a.GetRawValue()
		offset, _ := strconv.ParseFloat(value, 64)
		z = &token.LocalNumberToken{
			Value:  value,
			Start:  a.GetStart(),
			Offset: offset,
		}
	}
	// TODO: ensure the start correct since the spacebar might lost in process
	position := &token.PositionToken{
		Start: a.GetStart(),
		Value: &token.Vector3Position{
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
