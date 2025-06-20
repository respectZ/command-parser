package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clone = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "begin",
				Token:    token.KindPosition,
				Optional: false,
			},
			{
				Name:     "end",
				Token:    token.KindPosition,
				Optional: false,
			},
			{
				Name:     "destination",
				Token:    token.KindPosition,
				Optional: false,
			},
			{

				Name:     "maskMode",
				Token:    token.KindLiteral,
				Optional: true,
				LiteralValues: []string{
					"replace",
					"masked",
				},
			}, {
				Name:     "cloneMode",
				Token:    token.KindLiteral,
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
				Token:    token.KindPosition,
				Optional: false,
			},
			{
				Name:     "end",
				Token:    token.KindPosition,
				Optional: false,
			},
			{
				Name:     "destination",
				Token:    token.KindPosition,
				Optional: false,
			},
			{
				Name:     "maskMode",
				Token:    token.KindLiteral,
				Optional: false,
				LiteralValues: []string{
					"replace",
					"masked",
				},
			},
			{
				Name:     "cloneMode",
				Token:    token.KindLiteral,
				Optional: false,
				LiteralValues: []string{
					"normal",
					"force",
					"move",
				},
			},
			{
				Name:     "tileName",
				Token:    token.KindLiteral,
				Optional: false,
			},
			{
				Name:     "blockStates",
				Token:    token.KindMap,
				Optional: true,
			},
		},
	},
}
