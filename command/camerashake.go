package command

import (
	"github.com/respectZ/command-parser/token"
)

var Camerashake = Command{
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "action",
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"add",
					},
				},
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  false,
				},
				{
					Name:      "intensity",
					TokenKind: token.KindFloat,
					Optional:  true,
				},
				{
					Name:      "seconds",
					TokenKind: token.KindPositiveFloat,
					Optional:  true,
				},
				{
					Name:      "shakeType",
					TokenKind: token.KindLiteral,
					Optional:  true,
					LiteralValues: []string{
						"positional",
						"rotational",
					},
				},
			},
		},
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "action",
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"stop",
					},
				},
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  true,
				},
			},
		},
	},
}
