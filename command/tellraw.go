package command

import (
	"github.com/respectZ/command-parser/token"
)

var Tellraw = Command{
	Description: "Sends a JSON message to players.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "raw json message",
				TokenKind: token.KindRawMessage,
				Optional:  false,
			},
		}},
	},
}
