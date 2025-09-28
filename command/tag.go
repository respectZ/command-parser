package command

import (
	"github.com/respectZ/command-parser/token"
)

var Tag = Command{
	Description: "Manages tags stored in entities.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add", "remove"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagTag},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"list"},
			},
		}},
	},
}
