package command

import (
	"github.com/respectZ/command-parser/token"
)

var Fog = Command{
	Description: "Add or remove fog settings file",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"push"},
			},
			{
				Name:      "fogId",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagFogId},
			},
			{
				Name:      "userProvidedId",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagProvidedFog},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "mode",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pop", "remove"},
			},
			{
				Name:      "userProvidedId",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagProvidedFog},
			},
		}},
	},
}
