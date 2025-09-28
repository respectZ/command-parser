package command

import (
	"github.com/respectZ/command-parser/token"
)

var Give = Command{
	Description: "Gives an item to a player.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "player",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:      "itemName",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagItemId},
			},
			{
				Name:      "amount",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(1),
			},
			{
				Name:      "data",
				TokenKind: token.KindNumber,
				Optional:  true,
				Range:     rangeMin(0),
			},
			{
				Name:      "components",
				TokenKind: token.KindJson,
				Optional:  true,
				Tags:      []string{TagItemComponent},
			},
		}},
	},
}
