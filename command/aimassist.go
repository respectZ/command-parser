package command

import (
	"github.com/respectZ/command-parser/token"
)

var Aimassist = Command{
	Description: "Enable Aim Assist",
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "players",
					TokenKind: token.KindSelector,
					Optional:  false,
				},
				{
					Name:      "set",
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"set",
					},
				},
				{
					Name:      "x angle",
					TokenKind: token.KindFloat,
					Optional:  true,
					Range:     rangeMinMax(10, 90),
				},
				{
					Name:      "y angle",
					TokenKind: token.KindFloat,
					Optional:  true,
					Range:     rangeMinMax(10, 90),
				},
				{
					Name:      "max distance",
					TokenKind: token.KindFloat,
					Optional:  true,
					Range:     rangeMinMax(1, 16),
				},
				{
					Name:      "target mode",
					TokenKind: token.KindString,
					Optional:  true,
					LiteralValues: []string{
						"angle",
						"distance",
					},
				},
				{
					Name:      "preset id",
					TokenKind: token.KindString,
					Optional:  true,
					Tags:      []string{TagAimAssistPreset},
				},
			},
		},
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "players",
					TokenKind: token.KindSelector,
					Optional:  false,
				},
				{
					Name:      "clear",
					TokenKind: token.KindString,
					Optional:  false,
					LiteralValues: []string{
						"clear",
					},
				},
			},
		},
	},
}
