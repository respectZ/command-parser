package command

import (
	"github.com/respectZ/command-parser/token"
)

var Say = Command{
	Description: "Sends a message in the chat to other players.",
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
