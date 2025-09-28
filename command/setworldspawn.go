package command

import (
	"github.com/respectZ/command-parser/token"
)

var Setworldspawn = Command{
	Description: "Sets the world spawn.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "spawnPoint",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},
	},
}
