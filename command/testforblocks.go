package command

import (
	"github.com/respectZ/command-parser/token"
)

var Testforblocks = Command{
	Description: "Tests whether the blocks in two regions match.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "begin",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "end",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"all", "masked"},
			},
		}},
	},
}
