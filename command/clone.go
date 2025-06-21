package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clone = Command{
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "begin",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{
					Name:      "end",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{
					Name:      "destination",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{

					Name:      "maskMode",
					TokenKind: token.KindLiteral,
					Optional:  true,
					LiteralValues: []string{
						"replace",
						"masked",
					},
				}, {
					Name:      "cloneMode",
					TokenKind: token.KindLiteral,
					Optional:  true,
					LiteralValues: []string{
						"normal",
						"force",
						"move",
					},
				},
			},
		},
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "begin",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{
					Name:      "end",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{
					Name:      "destination",
					TokenKind: token.KindPosition,
					Optional:  false,
				},
				{
					Name:      "maskMode",
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"replace",
						"masked",
					},
				},
				{
					Name:      "cloneMode",
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"normal",
						"force",
						"move",
					},
				},
				{
					Name:      "tileName",
					TokenKind: token.KindLiteral,
					Optional:  false,
				},
				{
					Name:      "blockStates",
					TokenKind: token.KindMap,
					Optional:  true,
				},
			},
		},
	},
}
