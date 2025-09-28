package command

import (
	"github.com/respectZ/command-parser/token"
)

var Kill = Command{
	Description: "Kills entities (players, mobs, etc.).",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},
	},
}
