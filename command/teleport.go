package command

import (
	"github.com/respectZ/command-parser/token"
)

var Teleport = Command{
	Description: "Teleports entities (players, mobs, etc.).",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindPosition,
				Optional:  false,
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
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "destination",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "destination",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "checkForBlocks",
				TokenKind: token.KindBool,
				Optional:  true,
			},
		}},
	},
}
