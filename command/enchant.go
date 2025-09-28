package command

import (
	"github.com/respectZ/command-parser/token"
)

// TODO: Add context for limiting enchantments level based on enchantment type

var Enchantments = []string{
	"protection",
	"fire_protection",
	"feather_falling",
	"blast_protection",
	"projectile_protection",
	"thorns",
	"respiration",
	"depth_strider",
	"aqua_affinity",
	"sharpness",
	"smite",
	"bane_of_arthropods",
	"knockback",
	"fire_aspect",
	"looting",
	"efficiency",
	"silk_touch",
	"unbreaking",
	"fortune",
	"power",
	"punch",
	"flame",
	"infinity",
	"luck_of_the_sea",
	"lure",
	"frost_walker",
	"mending",
	"binding",
	"vanishing",
	"impaling",
	"riptide",
	"loyalty",
	"channeling",
	"multishot",
	"piercing",
	"quick_charge",
	"soul_speed",
	"swift_sneak",
	"wind_burst",
	"density",
	"breach",
}

var Enchant = Command{
	Description: "Adds an enchantment to a player's selected item.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "enchantmentName",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: Enchantments,
			},
			{
				Name:      "level",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "enchantmentId",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMinMax(0, 40),
			},
			{
				Name:      "level",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},
	},
}
