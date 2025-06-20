package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clone = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "begin",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{
				Name:     "end",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{
				Name:     "destination",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{

				Name:     "maskMode",
				Token:    token.TokenTypeLiteral,
				Optional: true,
				LiteralValues: []string{
					"replace",
					"masked",
				},
			}, {
				Name:     "cloneMode",
				Token:    token.TokenTypeLiteral,
				Optional: true,
				LiteralValues: []string{
					"normal",
					"force",
					"move",
				},
			},
		},

		{
			{
				Name:     "begin",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{
				Name:     "end",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{
				Name:     "destination",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
			{
				Name:     "maskMode",
				Token:    token.TokenTypeLiteral,
				Optional: false,
				LiteralValues: []string{
					"replace",
					"masked",
				},
			},
			{
				Name:     "cloneMode",
				Token:    token.TokenTypeLiteral,
				Optional: false,
				LiteralValues: []string{
					"normal",
					"force",
					"move",
				},
			},
			{
				Name:     "tileName",
				Token:    token.TokenTypeLiteral,
				Optional: false,
			},
			{
				Name:     "blockStates",
				Token:    token.TokenTypeMap,
				Optional: true,
			},
		},
	},
}
