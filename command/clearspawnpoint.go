package command

import (
	"github.com/rockide/command_parser/token"
)

var Clearspawnpoint = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "player",
				Token:    token.TokenTypeSelector,
				Optional: true,
			},
		},
	},
}
