package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clearspawnpoint = Command{
	Description: "Removes the spawn point for a player.",
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  true,
				},
			},
		},
	},
}
