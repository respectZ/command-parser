package command

import (
	"github.com/respectZ/command-parser/token"
)

var DamageCause = []string{
	"anvil",
	"block_explosion",
	"campfire",
	"charging",
	"contact",
	"drowning",
	"entity_attack",
	"entity_explosion",
	"fall",
	"falling_block",
	"fire",
	"fire_tick",
	"fireworks",
	"fly_into_wall",
	"freezing",
	"lava",
	"lightning",
	"mace_smash",
	"magic",
	"magma",
	"none",
	"override",
	"piston",
	"projectile",
	"ram_attack",
	"self_destruct",
	"sonic_boom",
	"soul_campfire",
	"stalactite",
	"stalagmite",
	"starve",
	"suffocation",
	"suicide",
	"temperature",
	"thorns",
	"void",
	"wither",
}

var Damage = Command{
	Description: "Apply damage to the specified entities.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "cause",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: DamageCause,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "cause",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: DamageCause,
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "damager",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},
	},
}
