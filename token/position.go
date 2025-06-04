package token

type PositionToken struct {
	Value    *Vector3Position `json:"value"`
	RawValue string           `json:"raw_value"`
	Start    uint32           `json:"start"`
}

type Vector3Position struct {
	X *LocalNumberToken `json:"x"`
	Y *LocalNumberToken `json:"y"`
	Z *LocalNumberToken `json:"z"`
}

func (p *PositionToken) GetType() TokenType {
	return TokenTypePosition
}

func (p *PositionToken) GetValue() any {
	return p.Value
}

func (p *PositionToken) GetRawValue() string {
	return p.RawValue
}

func (p *PositionToken) GetStart() uint32 {
	return p.Start
}

func (p *PositionToken) SetValue(input string) error {
	// // ~~~
	// // ^^^
	// // ~ ~ ~
	// // ~ 2 2
	// // ~2.2 24 24
	// // ~2.3~-2.3~
	// // -1.2 -4.2 -2.4
	// re := regexp.MustCompile(`\s+`)
	// parts := re.Split(input, -1)
	// position := make(map[rune]string)
	// if len(parts) == 3 {
	// 	// ~ ^ ^
	// 	// .2 -> fail
	// 	re := regexp.MustCompile(`(([~\^])-?(\d+)?(\.\d+)?)|(-?\d+(\.\d+)?)`)
	// 	var notation rune
	// 	for i, part := range parts {
	// 		if part[0] == '.' {
	// 			return fmt.Errorf("cannot start with a dot")
	// 		}
	// 		matches := re.FindAllStringSubmatch(part, -1)
	// 		if len(matches[0][2]) == 1 {
	// 			foundRune := rune(matches[0][2][0])
	// 			if notation == 0 {
	// 				notation = foundRune
	// 			} else if notation != foundRune {
	// 				return fmt.Errorf("inconsistent notation, expected %s got %s", string(notation), string(foundRune))
	// 			}
	// 		}
	// 		// Assign position
	// 		switch i {
	// 		case 0:
	// 			position['x'] = part
	// 		case 1:
	// 			position['y'] = part
	// 		case 2:
	// 			position['z'] = part
	// 		}
	// 	}
	// } else if len(parts) == 1 {
	// 	// ~~~
	// 	// ^^^
	// 	part := parts[0]
	// 	re := regexp.MustCompile(`([~\^])-?(\d+)?(\.\d+)?`)
	// 	var notation rune
	// 	matches := re.FindAllStringSubmatch(part, -1)
	// 	if len(matches) != 3 {
	// 		return fmt.Errorf("expected 3 notations")
	// 	}
	// 	for i, match := range matches {
	// 		foundRune := rune(match[1][0])
	// 		if notation == 0 {
	// 			notation = foundRune
	// 		} else if notation != foundRune {
	// 			return fmt.Errorf("inconsistent notation, expected %s got %s", string(notation), string(foundRune))
	// 		}
	// 		// Assign position
	// 		switch i {
	// 		case 0:
	// 			position['x'] = part
	// 		case 1:
	// 			position['y'] = part
	// 		case 2:
	// 			position['z'] = part
	// 		}
	// 	}
	// } else {
	// 	return fmt.Errorf("not a valid position")
	// }
	// p.Value = position
	return nil
}
