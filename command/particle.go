package command

import (
	"github.com/respectZ/command-parser/token"
)

var Particle = Command{
	Description: "Creates a particle emitter",
	Overloads: []CommandOverload{
		{Parameters: []CommandOverloadParameter{
			{
				Name:      "effect",
				TokenKind: token.KindString,
				Optional:  false,
				Tags:      []string{TagParticleId},
			},
			{
				Name:      "position",
				TokenKind: token.KindPosition,
				Optional:  true,
			},
		}},
	},
}
