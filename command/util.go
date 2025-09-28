package command

import (
	"errors"
	"math"

	"github.com/respectZ/command-parser/token"
)

func positiveFloat(tok token.Token) error {
	floatTok, ok := tok.(*token.FloatToken)
	if !ok {
		return nil
	}
	// Positive float only
	if floatTok.Value < 0 {
		return errors.New("value must be a positive float")
	}
	return nil
}

func rangeMinMax(min, max float64) *Range {
	return &Range{
		Min: min,
		Max: max,
	}
}

func rangeMin(min float64) *Range {
	return &Range{
		Min: min,
		Max: math.Inf(1),
	}
}

func rangeMax(max float64) *Range {
	return &Range{
		Min: math.Inf(-1),
		Max: max,
	}
}
