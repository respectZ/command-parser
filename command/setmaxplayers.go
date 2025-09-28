package command

import (
	"github.com/respectZ/command-parser/token"
)

var Setmaxplayers = Command{
	Description: "Sets the maximum number of players for this game session.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "maxPlayers",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMinMax(1, 40),
			},
		}},
	},
}
