package command

import (
	"github.com/respectZ/command-parser/token"
)

var Time = Command{
	Description: "Changes or queries the world's game time.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:          "time",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"day", "midnight", "night", "noon", "sunrise", "sunset"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"query"},
			},
			{
				Name:          "time",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"day", "daytime", "gametime"},
				Tags:          []string{TagUseNamed},
			},
		}},
	},
}
