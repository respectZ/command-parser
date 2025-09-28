package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

var Recipe = Command{
	Description: "Unlocks recipe in the recipe book for a player.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "give",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"give"},
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "recipe",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Recipe,
				Tags:          []string{TagRecipe},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "take",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"take"},
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "recipe",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Recipe,
				Tags:          []string{TagRecipe},
			},
		}},
	},
}
