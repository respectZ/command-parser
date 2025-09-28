package command

import (
	"github.com/respectZ/command-parser/token"
)

var Dialogue = Command{
	Description: "Opens NPC dialogue for a player.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "open",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"open"},
			},
			{
				Name:      "npc",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "sceneName",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagDialogue},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "change",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"change"},
			},
			{
				Name:      "npc",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "sceneName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagDialogue},
			},
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  true,
			},
		}},
	},
}
