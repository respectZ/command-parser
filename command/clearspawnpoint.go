package command

import (
	"github.com/respectZ/command-parser/token"
)

var Clearspawnpoint = Command{
	Overloads: []CommandOverload{
		{
			Parameters: []CommandOverloadParameter{
				{
					Name:      "player",
					TokenKind: token.KindSelector,
					Optional:  true,
				},
			},
		},
	},
}
