package command

import (
	"github.com/respectZ/command-parser/command/vanilla"
	"github.com/respectZ/command-parser/token"
)

var Camera = Command{
	Description: "Issues a camera instruction",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtEntity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "pos",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:      "facing",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "lookAtPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:      "easeType",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "pos",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtEntity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:      "facing",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "lookAtPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:      "easeType",
				TokenKind: token.KindString,
				Optional:  false,
			},
			{
				Name:      "default",
				TokenKind: token.KindString,
				Optional:  true,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtEntity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "targetEntity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"target_entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "targetEntity",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"target_entity"},
			},
			{
				Name:      "entity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "targetCenterOffset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"target_center_offset"},
			},
			{
				Name:      "xTargetCenterOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yTargetCenterOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zTargetCenterOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "removeTarget",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"remove_target"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "ease",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"ease"},
			},
			{
				Name:      "easeTime",
				TokenKind: token.KindFloat,
				Optional:  false,
				Range:     rangeMin(0),
				Matcher:   positiveFloat,
			},
			{
				Name:          "easeType",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: vanilla.Ease,
				Tags:          []string{TagUseNamed},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
			{
				Name:          "view_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"view_offset"},
			},
			{
				Name:      "xViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yViewOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:          "entity_offset",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"entity_offset"},
			},
			{
				Name:      "xEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "yEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "zEntityOffset",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "pos",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"pos"},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "rot",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"rot"},
			},
			{
				Name:      "xRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagPitch},
				Range:     rangeMinMax(-90, 90),
			},
			{
				Name:      "yRot",
				TokenKind: token.KindLocalNumber,
				Optional:  false,
				Tags:      []string{TagYaw},
				Range:     rangeMinMax(-180, 180),
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtEntity",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "facing",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"facing"},
			},
			{
				Name:      "lookAtPosition",
				TokenKind: token.KindPosition,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "set",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"set"},
			},
			{
				Name:      "preset",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagCameraPreset},
			},
			{
				Name:          "default",
				TokenKind:     token.KindString,
				Optional:      true,
				LiteralValues: []string{"default"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "clear",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"clear"},
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "fade",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"fade"},
			},
			{
				Name:          "time",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"time"},
			},
			{
				Name:      "fadeInSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "holdSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "fadeOutSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:          "color",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"color"},
			},
			{
				Name:      "red",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "green",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "blue",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "fade",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"fade"},
			},
			{
				Name:          "time",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"time"},
			},
			{
				Name:      "fadeInSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "holdSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
			{
				Name:      "fadeOutSeconds",
				TokenKind: token.KindFloat,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "fade",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"fade"},
			},
			{
				Name:          "color",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"color"},
			},
			{
				Name:      "red",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "green",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
			{
				Name:      "blue",
				TokenKind: token.KindNumber,
				Optional:  false,
			},
		}},

		{Parameters: []CommandOverloadParameter{
			{
				Name:      "players",
				TokenKind: token.KindSelector,
				Optional:  false,
			},
			{
				Name:          "fade",
				TokenKind:     token.KindString,
				Optional:      false,
				LiteralValues: []string{"fade"},
			},
		}},
	},
}
