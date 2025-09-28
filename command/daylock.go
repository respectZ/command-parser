package command

import (
	"github.com/respectZ/command-parser/token"
)

var Daylock = Command{
	Description: "Locks and unlocks the day-night cycle.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "lock",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},
	},
}
