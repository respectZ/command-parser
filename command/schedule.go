package command

import (
	"fmt"

	"github.com/respectZ/command-parser/token"
)

// TODO: Move matcher to struct field, with suffix.

var Schedule = Command{
	Description: "Schedules an action to be executed once an area is loaded, or after a certain amount of time.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"delay"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
			{
				Name:      "time",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(1),
			},
			{
				Name:          "DelayMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"append", "replace"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"delay"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
			{
				Name:      "time",
				TokenKind: token.KindSuffixedNumber,
				Optional:  false,
				Range:     rangeMin(1),
				Matcher: func(tok token.Token) error {
					if cast, ok := tok.(*token.SuffixedNumberToken); ok {
						if cast.Suffix == "D" {
							return nil
						}
					}
					return fmt.Errorf("invalid suffixed number value")
				},
			},
			{
				Name:          "DelayMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"append", "replace"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"delay"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
			{
				Name:      "time",
				TokenKind: token.KindSuffixedNumber,
				Optional:  false,
				Range:     rangeMin(1),
				Matcher: func(tok token.Token) error {
					if cast, ok := tok.(*token.SuffixedNumberToken); ok {
						if cast.Suffix == "S" {
							return nil
						}
					}
					return fmt.Errorf("invalid suffixed number value")
				},
			},
			{
				Name:          "DelayMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"append", "replace"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"delay"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
			{
				Name:      "time",
				TokenKind: token.KindSuffixedNumber,
				Optional:  false,
				Range:     rangeMin(1),
				Matcher: func(tok token.Token) error {
					if cast, ok := tok.(*token.SuffixedNumberToken); ok {
						if cast.Suffix == "T" {
							return nil
						}
					}
					return fmt.Errorf("invalid suffixed number value")
				},
			},
			{
				Name:          "DelayMode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"append", "replace"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"delay"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"on_area_loaded"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"on_area_loaded"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:          "type",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"circle"},
			},
			{
				Name:      "center",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "radius",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"on_area_loaded"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:          "type",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"tickingarea"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagTickingArea},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"on_area_loaded"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
			{
				Name:      "cleartype",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{"tickingarea"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagTickingArea},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagFunctionFile},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"on_area_loaded"},
			},
			{
				Name:          "condition",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
			{
				Name:          "cleartype",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"function"},
			},
			{
				Name:      "function",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFunctionFile},
			},
		}},
	},
}
