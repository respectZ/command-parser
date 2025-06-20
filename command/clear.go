package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clear = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "player",
				Token:    token.TokenTypeSelector,
				Optional: false,
			},
			{
				Name:     "itemName",
				Token:    token.TokenTypeLiteral,
				Optional: true,
			},
			{
				Name:     "data",
				Token:    token.TokenTypeNumber,
				Optional: true,
			},
			{
				Name:     "maxCount",
				Token:    token.TokenTypeNumber,
				Optional: true,
			},
		},
	},
}
