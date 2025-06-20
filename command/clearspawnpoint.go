package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clearspawnpoint = Command{
	Overloads: [][]CommandOverload{
		{
			{
				Name:     "player",
				Token:    token.KindSelector,
				Optional: true,
			},
		},
	},
}
