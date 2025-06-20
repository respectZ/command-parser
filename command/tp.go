package command

import "github.com/respectZ/command-parser/token"

var Tp = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "position",
				Token:    token.TokenTypePosition,
				Optional: false,
			},
		},
	},
}
