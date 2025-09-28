package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

var Replaceitem = Command{
	Description: "Replaces items in inventories.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "block",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"block"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"slot.container"},
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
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
			},
			{
				Name:      "components",
				TokenKind: token.KindJson,
				Optional:  true,
				Tags:      []string{TagItemComponent},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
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
			},
			{
				Name:      "components",
				TokenKind: token.KindJson,
				Optional:  true,
				Tags:      []string{TagItemComponent},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "block",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"block"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"slot.container"},
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:          "oldItemHandling",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"keep", "replace"},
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
			},
			{
				Name:      "components",
				TokenKind: token.KindJson,
				Optional:  true,
				Tags:      []string{TagItemComponent},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "entity",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "target",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
				Range:     rangeMin(0),
			},
			{
				Name:          "oldItemHandling",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"keep", "replace"},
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
