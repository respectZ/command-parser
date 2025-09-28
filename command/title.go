package command

import (
	"github.com/respectZ/command-parser/token"
)

var Title = Command{
	Description: "Controls screen titles.",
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
				Name:      "titleText",
				TokenKind: token.KindString,
				Optional:  false,
				Greedy:    true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "times",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "fadeIn",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:      "stay",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:      "fadeOut",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
			},
		}},
	},
}
