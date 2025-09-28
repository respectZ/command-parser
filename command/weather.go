package command

import (
	"github.com/respectZ/command-parser/token"
)

var Weather = Command{
	Description: "Sets the weather.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "type",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear", "rain", "thunder"},
			},
			{
				Name:      "duration",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "query",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"query"},
			},
		}},
	},
}
