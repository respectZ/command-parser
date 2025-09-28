package command

import (
	"github.com/respectZ/command-parser/token"
)

var Ride = Command{
	Description: "Makes entities ride other entities, stops entities from riding, makes rides evict their riders, or summons rides or riders.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "riders",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"start_riding"},
			},
			{
				Name:      "ride",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "teleportRules",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"teleport_ride", "teleport_rider"},
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "howToFill",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"if_group_fits", "until_full"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "riders",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"stop_riding"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "rides",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"evict_riders"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "rides",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"summon_rider"},
			},
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId, TagUseNamed},
			},
			{
				Name:      "spawnEvent",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagEntityEvent, TagUseNamed},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "riders",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"summon_ride"},
			},
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId, TagUseNamed},
			},
			{
				Name:          "rideRules",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"no_ride_change", "reassign_rides", "skip_rides"},
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "spawnEvent",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagEntityEvent, TagUseNamed},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},
	},
}
