package command

import (
	"github.com/respectZ/command-parser/token"
)

var Difficulty = Command{
	Description: "Sets the difficulty level.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "difficulty",
				TokenKind: token.KindString,
				Optional:  false,
				LiteralValues: []string{
					"e",
					"easy",
					"h",
					"hard",
					"n",
					"normal",
					"p",
					"peaceful",
				},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "difficulty",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMinMax(0, 3),
			},
		}},
	},
}
