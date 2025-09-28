package command

import (
	"github.com/respectZ/command-parser/token"
)

var Controlscheme = Command{
	Description: "Sets or clears control scheme.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "control scheme",
				TokenKind: token.KindString,
				Optional:  false,
				LiteralValues: []string{
					"camera_relative",
					"camera_relative_strafe",
					"player_relative",
					"player_relative_strafe",
					"locked_player_relative_strafe",
				},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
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
	},
}
