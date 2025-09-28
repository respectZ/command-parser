package command

import (
	"github.com/respectZ/command-parser/token"
)

var Op = Command{
	Description: "Grants operator status to a player.",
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
