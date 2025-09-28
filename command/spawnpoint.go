package command

import (
	"github.com/respectZ/command-parser/token"
)

var Spawnpoint = Command{
	Description: "Sets the spawn point for a player.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
			{
				Name:      "spawnPos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},
	},
}
