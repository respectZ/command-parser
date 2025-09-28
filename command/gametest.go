package command

import (
	"github.com/respectZ/command-parser/token"
)

var Gametest = Command{
	Description: "Interacts with gametest.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"runthis"},
				Tags:          []string{TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"run"},
			},
			{
				Name:      "testName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagGametest},
			},
			{
				Name:      "rotationSteps",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(0),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"run"},
			},
			{
				Name:      "testName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagGametest},
			},
			{
				Name:      "stopOnFailure",
				TokenKind: token.KindBool,
				Optional:  false,
			},
			{
				Name:      "repeatCount",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(1),
			},
			{
				Name:      "rotationSteps",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(0),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"runset"},
			},
			{
				Name:      "tag",
				TokenKind: token.KindString,
				Optional:  true,
			},
			{
				Name:      "rotationSteps",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"runsetuntilfail"},
			},
			{
				Name:      "tag",
				TokenKind: token.KindString,
				Optional:  true,
			},
			{
				Name:      "rotationSteps",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(0),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clearall"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"create"},
			},
			{
				Name:      "testName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagGametest},
			},
			{
				Name:      "width",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
			{
				Name:      "height",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
			{
				Name:      "depth",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"runthese"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"stopall"},
			},
		}},
	},
}
