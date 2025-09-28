package command

import (
	"github.com/respectZ/command-parser/token"
)

var Event = Command{
	Description: "Triggers an event for the specified object(s)",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "eventName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityEvent},
			},
		}},
	},
}
