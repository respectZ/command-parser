package command

import (
	"github.com/respectZ/command-parser/token"
)

var Locate = Command{
	Description: "Displays the coordinates for the closest structure or biome of a given type.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"structure"},
			},
			{
				Name:      "structure",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagJigsaw},
			},
			{
				Name:      "useNewChunksOnly",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "subcommand",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"biome"},
			},
			{
				Name:      "biome",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagBiome},
			},
		}},
	},
}
