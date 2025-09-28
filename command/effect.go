package command

import (
	"github.com/respectZ/command-parser/token"
)

var Effects = []string{
	"absorption",
	"bad_omen",
	"blindness",
	"conduit_power",
	"darkness",
	"fatal_poison",
	"fire_resistance",
	"haste",
	"health_boost",
	"hunger",
	"infested",
	"instant_damage",
	"instant_health",
	"invisibility",
	"jump_boost",
	"levitation",
	"mining_fatigue",
	"nausea",
	"night_vision",
	"oozing",
	"poison",
	"raid_omen",
	"regeneration",
	"resistance",
	"saturation",
	"slow_falling",
	"slowness",
	"speed",
	"strength",
	"trial_omen",
	"village_hero",
	"water_breathing",
	"weakness",
	"weaving",
	"wind_charged",
	"wither",
}

var Effect = Command{
	Description: "Add or remove status effects.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "Mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
			{
				Name:          "effect",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: Effects,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "effect",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: Effects,
			},
			{
				Name:      "seconds",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMinMax(0, 1000000),
			},
			{
				Name:      "amplifier",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMinMax(0, 255),
			},
			{
				Name:      "hideParticles",
				TokenKind: token.KindBool,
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
				Name:          "effect",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: Effects,
			},
			{
				Name:          "Mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"infinite"},
			},
			{
				Name:      "amplifier",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMinMax(0, 255),
			},
			{
				Name:      "hideParticles",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},
	},
}
