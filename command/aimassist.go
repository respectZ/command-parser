package command

import (
	"fmt"

	"github.com/respectZ/command-parser/token"
)

var Aimassist = Command{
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
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"set",
					},
				},
				{
					Name:      "x angle",
					TokenKind: token.KindFloat,
					Optional:  true,
					Match: func(tok token.Token) error {
						// 10 to 90
						value := tok.GetValue().(float64)
						if value < 10 || value > 90 {
							return fmt.Errorf("x angle must be between 10 and 90, got %f", value)
						}
						return nil
					},
				},
				{
					Name:      "y angle",
					TokenKind: token.KindFloat,
					Optional:  true,
					Match: func(tok token.Token) error {
						value := tok.GetValue().(float64)
						// 10 to 90
						if value < 10 || value > 90 {
							return fmt.Errorf("y angle must be between 10 and 90, got %f", value)
						}
						return nil
					},
				},
				{
					Name:      "max distance",
					TokenKind: token.KindFloat,
					Optional:  true,
					Match: func(tok token.Token) error {
						value := tok.GetValue().(float64)
						// 1 to 16
						if value < 1 || value > 16 {
							return fmt.Errorf("max distance must be between 1 and 16, got %f", value)
						}
						return nil
					},
				},
				{
					Name:      "target mode",
					TokenKind: token.KindLiteral,
					Optional:  true,
					LiteralValues: []string{
						"angle",
						"distance",
					},
				},
				// TODO: Aimassist preset
				// {
				// 	Name:     "preset id",
				// 	Token:    token.TokenTypeID,
				// 	Optional: true,
				// },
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
					TokenKind: token.KindLiteral,
					Optional:  false,
					LiteralValues: []string{
						"clear",
					},
				},
			},
		},
	},
}
