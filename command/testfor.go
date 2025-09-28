package command

import (
	"github.com/respectZ/command-parser/token"
)

var Testfor = Command{
	Description: "Counts entities (players, mobs, items, etc.) matching specified conditions.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},
	},
}
