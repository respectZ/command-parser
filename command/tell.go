package command

import (
	"github.com/respectZ/command-parser/token"
)

var Tell = Command{
	Description: "Sends a private message to one or more players.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "message",
				TokenKind: token.KindString,
				Optional:  false,
				Greedy:    true,
			},
		}},
	},
}
