package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clone = Command{
	Description: "Clones blocks from one region to another.",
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
					TokenKind: token.KindString,
					Optional:  true,
					LiteralValues: []string{
						"replace",
						"masked",
					},
				}, {
					Name:      "cloneMode",
					TokenKind: token.KindString,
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
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"replace",
						"masked",
					},
				},
				{
					Name:      "cloneMode",
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"normal",
						"force",
						"move",
					},
				},
				{
					Name:      "tileName",
					TokenKind: token.KindString,
					Optional:  false,
					Tags:      []string{TagItemId},
				},
				{
					Name:      "blockStates",
					TokenKind: token.KindMap,
					Optional:  true,
					Tags:      []string{TagBlockState},
				},
			},
		},
	},
}
