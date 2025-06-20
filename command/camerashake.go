package command

import (
	"github.com/respectZ/command-parser/token"
)

var Camerashake = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "action",
				Token:    token.KindLiteral,
				Optional: false,
				LiteralValues: []string{
					"add",
				},
			},
			{
				Name:     "player",
				Token:    token.KindSelector,
				Optional: false,
			},
			{
				Name:     "intensity",
				Token:    token.KindFloat,
				Optional: true,
			},
			{
				Name:     "seconds",
				Token:    token.KindPositiveFloat,
				Optional: true,
			},
			{
				Name:     "shakeType",
				Token:    token.KindLiteral,
				Optional: true,
				LiteralValues: []string{
					"positional",
					"rotational",
				},
			},
		},

		{
			{
				Name:     "action",
				Token:    token.KindLiteral,
				Optional: false,
				LiteralValues: []string{
					"stop",
				},
			},
			{
				Name:     "player",
				Token:    token.KindSelector,
				Optional: true,
			},
		},
	},
}
