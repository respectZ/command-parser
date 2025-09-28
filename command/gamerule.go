package command

import (
	"github.com/respectZ/command-parser/token"
)

var boolGameRule = []string{
	"commandblockoutput",
	"commandblocksenabled",
	"dodaylightcycle",
	"doentitydrops",
	"dofiretick",
	"doimmediaterespawn",
	"doinsomnia",
	"dolimitedcrafting",
	"domobloot",
	"domobspawning",
	"dotiledrops",
	"doweathercycle",
	"drowningdamage",
	"falldamage",
	"firedamage",
	"freezedamage",
	"keepinventory",
	"locatorbar",
	"mobgriefing",
	"naturalregeneration",
	"projectilescanbreakblocks",
	"pvp",
	"recipesunlock",
	"respawnblocksexplode",
	"sendcommandfeedback",
	"showbordereffect",
	"showcoordinates",
	"showdaysplayed",
	"showdeathmessages",
	"showtags",
	"tntexplodes",
	"tntexplosiondropdecay",
}

var intGameRule = []string{
	"maxcommandchainlength",
	"randomtickspeed",
	"functioncommandlimit",
	"spawnradius",
	"playersleepingpercentage",
}

var Gamerule = Command{
	Description: "Sets or queries a game rule value.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "rule",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: boolGameRule,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "value",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "rule",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: intGameRule,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "value",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},
	},
}
