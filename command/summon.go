package command

import (
	"github.com/respectZ/command-parser/token"
)

var Summon = Command{
	Description: "Summons an entity.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId},
			},
			{
				Name:      "spawnPos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  true,
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  true,
			},
			{
				Name:      "spawnEvent",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagEntityEvent},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "spawnPos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId},
			},
			{
				Name:      "spawnPos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "spawnEvent",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagEntityEvent},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entityType",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagEntityId},
			},
			{
				Name:      "spawnPos",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtEntity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "spawnEvent",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagEntityEvent},
			},
			{
				Name:      "nameTag",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},
	},
}
