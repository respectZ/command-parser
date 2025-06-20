package command

import (
	"github.com/respectZ/command-parser/token"
)

var Camerashake = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "action",
				Token:    token.TokenTypeLiteral,
				Optional: false,
				LiteralValues: []string{
					"add",
				},
			},
			{
				Name:     "player",
				Token:    token.TokenTypeSelector,
				Optional: false,
			},
			{
				Name:     "intensity",
				Token:    token.TokenTypeFloat,
				Optional: true,
			},
			{
				Name:     "seconds",
				Token:    token.TokenTypePositiveFloat,
				Optional: true,
			},
			{
				Name:     "shakeType",
				Token:    token.TokenTypeLiteral,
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
				Token:    token.TokenTypeLiteral,
				Optional: false,
				LiteralValues: []string{
					"stop",
				},
			},
			{
				Name:     "player",
				Token:    token.TokenTypeSelector,
				Optional: true,
			},
		},
	},
}
