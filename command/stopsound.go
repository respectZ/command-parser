package command

import (
	"github.com/respectZ/command-parser/token"
)

var Stopsound = Command{
	Description: "Stops a sound.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "sound",
				TokenKind: token.KindString,
				Optional:  true,
				Tags:      []string{TagSoundDefinition},
			},
		}},
	},
}
