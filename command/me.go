package command

import (
	"github.com/respectZ/command-parser/token"
)

var Me = Command{
	Description: "Displays a message about yourself.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "message",
				TokenKind: token.KindString,
				Optional:  false,
				Greedy:    true,
			},
		}},
	},
}
