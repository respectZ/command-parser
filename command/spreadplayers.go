package command

import (
	"github.com/respectZ/command-parser/token"
)

// TODO: Max range context, minimum should be spreadDistance + 1

var Spreadplayers = Command{
	Description: "Teleports entities to random locations.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "x",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
			},
			{
				Name:      "z",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
			},
			{
				Name:      "spreadDistance",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:      "maxRange",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(1),
			},
			{
				Name:      "victim",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "maxHeight",
				TokenKind: token.KindNumber,
				Optional:  true,
			},
		}},
	},
}
