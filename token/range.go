package token

import (
	"fmt"
	"math"
	"strconv"
)

type RangeToken struct {
	Value    [2]int `json:"value"`
	RawValue string `json:"raw_value"`
	Start    uint32 `json:"start"`
}

func (r *RangeToken) GetKind() TokenKind {
	return KindRange
}

func (r *RangeToken) GetValue() any {
	return r.Value
}

func (r *RangeToken) GetRawValue() string {
	return r.RawValue
}

func (r *RangeToken) GetStart() uint32 {
	return r.Start
}

func (r *RangeToken) SetValue(input string) error {
	if len(input) < 3 {
		return fmt.Errorf("invalid range: %s", input)
	}
	// -Inf to N
	//  ..N
	if input[:2] == ".." {
		value, err := strconv.Atoi(input[2:])
		if err != nil {
			return err
		}
		r.Value = [2]int{math.MinInt32, value}
		r.RawValue = input
		return nil
	}
	// N to +Inf
	// N..
	if input[len(input)-2:] == ".." {
		value, err := strconv.Atoi(input[:len(input)-2])
		if err != nil {
			return err
		}
		r.Value = [2]int{value, math.MaxInt32}
		r.RawValue = input
		return nil
	}
	// N to M
	// N..M
	parts := [2]string{}
	found := false
	for i := range input {
		if input[i] == '.' && i+1 < len(input) && input[i+1] == '.' {
			parts[0] = input[:i]
			parts[1] = input[i+2:]
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("invalid range: %s", input)
	}
	var floats [2]int
	for i := range parts {
		value, err := strconv.Atoi(parts[i])
		if err != nil {
			return err
		}
		floats[i] = value
	}
	r.Value = floats
	r.RawValue = input
	return nil
}
