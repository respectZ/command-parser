package command

import "github.com/respectZ/command-parser/token"

type Command struct {
	Description string            `json:"description,omitempty"`
	Overloads   []CommandOverload `json:"overloads"`
}

type CommandOverload struct {
	Parameters []CommandOverloadParameter `json:"parameters"`
}

type CommandOverloadParameter struct {
	// Name of the parameter
	Name string `json:"name"`
	// Type of the parameter
	TokenKind token.TokenKind `json:"token"`
	// Whether the parameter is optional
	Optional bool `json:"optional"`
	// Tags for the parameter
	Tags []string `json:"tags,omitempty"`
	// Literal values for the parameter, if applicable.
	LiteralValues []string `json:"-"`
	// Custom matcher function for the parameter, if applicable.
	Matcher func(tok token.Token) error `json:"-"`
	// Whether the parameter is greedy (consumes all remaining input).
	// Only applicable for the last parameter in an overload with TokenKind String.
	Greedy bool `json:"greedy,omitempty"`
	// Range for the parameter. Only applicable for numeric types.
	*Range `json:"-"`
}

type Range struct {
	Min float64
	Max float64
}

type CommandResult struct {
	Name             string                  `json:"name"`
	Tokens           []token.Token           `json:"tokens"`
	Overloads        []CommandOverloadResult `json:"overloads"`
	ActiveParamIndex int                     `json:"activeParamIndex"` // -1 if no next param
}

type CommandOverloadResult struct {
	Index      int                        `json:"index"`
	Parameters []CommandOverloadParameter `json:"parameters"`
}

const (
	TagAimAssistPreset     = "aimassist_preset"
	TagBiome               = "biome"
	TagBlockId             = "block_id"
	TagBlockState          = "block_state"
	TagCameraPreset        = "camera_preset"
	TagClientAnimation     = "client_animation"
	TagDialogue            = "dialogue"
	TagDimension           = "dimension"
	TagEntityEvent         = "entity_event"
	TagEntityId            = "entity_id"
	TagFeature             = "feature"
	TagFeatureRule         = "feature_rule"
	TagFogId               = "fog_id"
	TagFunctionFile        = "function_file"
	TagGametest            = "gametest"
	TagItemComponent       = "item_component"
	TagItemId              = "item_id"
	TagJigsaw              = "jigsaw"
	TagJigsawStructure     = "jigsaw_structure"
	TagJigsawTemplatePool  = "jigsaw_template_pool"
	TagLootTable           = "loot_table"
	TagMolang              = "molang"
	TagMusicTrack          = "music_track"
	TagParticleId          = "particle_id"
	TagPitch               = "pitch"
	TagProvidedFog         = "provided_fog"
	TagRecipe              = "recipe"
	TagScoreboardObjective = "scoreboard_objective"
	TagScriptEvent         = "script_event"
	TagSoundDefinition     = "sound_definition"
	TagStructure           = "structure"
	TagTag                 = "tag"
	TagTickingArea         = "tickingarea"
	TagUseNamed            = "use_named"
	TagYaw                 = "yaw"
)
