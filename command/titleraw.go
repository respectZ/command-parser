package command

import (
	"github.com/respectZ/command-parser/token"
)

var Titleraw = Command{
	Description: "Controls screen titles with JSON messages.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "clear",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "reset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"reset"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "titleLocation",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"title", "subtitle", "actionbar"},
			},
			{
				Name:      "raw json titleText",
				TokenKind: token.KindRawMessage,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "times",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"times"},
			},
			{
				Name:      "fadeIn",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "stay",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "fadeOut",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},
	},
}
