package command

import (
	"github.com/respectZ/command-parser/token"
)

var gamemodes = []string{
	"a",
	"adventure",
	"c",
	"creative",
	"d",
	"default",
	"s",
	"spectator",
	"survival",
}

var Gamemode = Command{
	Description: "Sets a player's game mode.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "gameMode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: gamemodes,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "gameMode",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMinMax(0, 2),
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},
	},
}
