package command

import (
	"github.com/respectZ/command-parser/token"
)

var Mobevent = Command{
	Description: "Controls what mob events are allowed to run.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "event",
				TokenKind: token.KindString,
				Optional:  false,
				LiteralValues: []string{
					"events_enabled",
					"minecraft:ender_dragon_event",
					"minecraft:pillager_patrols_event",
					"minecraft:wandering_trader_event",
				},
			},
			{
				Name:      "value",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},
	},
}
