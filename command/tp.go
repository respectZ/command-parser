package command

import "github.com/rockide/command_parser/token"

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
