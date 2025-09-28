package command

import (
	"github.com/respectZ/command-parser/token"
)

var Deop = Command{
	Description: "Revokes operator status from a player.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},
	},
}
