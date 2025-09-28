package command

import (
	"github.com/respectZ/command-parser/token"
)

var Script = Command{
	Description: "Script debugger commands.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"debugger"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"listen"},
			},
			{
				Name:      "port",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(1),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"debugger"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"connect"},
			},
			{
				Name:      "host",
				TokenKind: token.KindString,
				Optional:  true,
			},
			{
				Name:      "port",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(1),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"debugger"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"close"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"profiler"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"start"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"profiler"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"stop"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"diagnostics"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"startcapture"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"diagnostics"},
			},
			{
				Name:          "action",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"stopcapture"},
			},
		}},
	},
}
