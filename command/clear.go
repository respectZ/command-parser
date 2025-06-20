package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clear = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "player",
				Token:    token.KindSelector,
				Optional: false,
			},
			{
				Name:     "itemName",
				Token:    token.KindLiteral,
				Optional: true,
			},
			{
				Name:     "data",
				Token:    token.KindNumber,
				Optional: true,
			},
			{
				Name:     "maxCount",
				Token:    token.KindNumber,
				Optional: true,
			},
		},
	},
}
