package command

import (
	"github.com/respectZ/command-parser/token"
)

var Tickingarea = Command{
	Description: "Add, remove, or list ticking areas.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:      "from",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "to",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagTickingArea},
			},
			{
				Name:      "preload",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"add"},
			},
			{
				Name:          "circle",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"circle"},
			},
			{
				Name:      "center",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "radius",
				TokenKind: token.KindString,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagTickingArea},
			},
			{
				Name:      "preload",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"remove"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"remove"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagTickingArea},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"remove_all"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"list"},
			},
			{
				Name:          "all-dimensions",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"all-dimensions"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"preload"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "preload",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"preload"},
			},
			{
				Name:      "name",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagTickingArea},
			},
			{
				Name:      "preload",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},
	},
}
