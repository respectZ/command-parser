package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

var Loot = Command{
	Description: "Drops the given loot table into the specified inventory or into the world.",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"spawn"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"spawn"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"spawn"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"give"},
			},
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"give"},
			},
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"give"},
			},
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"insert"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"insert"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"insert"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
			{
				Name:          "entity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "slotType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.EquipmentSlot,
			},
			{
				Name:      "slotId",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"loot"},
			},
			{
				Name:      "loot_table",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagLootTable},
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"kill"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:      "count",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:          "target",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"replace"},
			},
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
			},
			{
				Name:          "source",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"mine"},
			},
			{
				Name:      "TargetBlockPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "<tool>|mainhand|offhand",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"mainhand", "offhand"},
				Tags:          []string{TagItemId, TagUseNamed},
			},
		}},
	},
}
