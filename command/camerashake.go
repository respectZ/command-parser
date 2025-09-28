package command

import (
	"github.com/respectZ/command-parser/token"
)

var Camerashake = Command{
	Description: "Applies shaking to the players' camera with a specified intensity and duration.",
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "action",
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"add",
					},
				},
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  false,
				},
				{
					Name:      "intensity",
					TokenKind: token.KindFloat,
					Optional:  true,
				},
				{
					Name:      "seconds",
					TokenKind: token.KindFloat,
					Optional:  true,
					Range:     rangeMin(0),
					Matcher:   positiveFloat,
				},
				{
					Name:      "shakeType",
					TokenKind: token.KindString,
					Optional:  true,
					LiteralValues: []string{
						"positional",
						"rotational",
					},
				},
			},
		},
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "action",
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"stop",
					},
				},
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  true,
				},
			},
		},
	},
}
