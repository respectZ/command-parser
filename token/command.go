package token

type CommandToken struct {
	Value string `json:"value"`
	Start uint32 `json:"start"`
}

func (c *CommandToken) GetKind() TokenKind {
	return KindCommand
}

func (c *CommandToken) GetValue() any {
	return c.Value
}

func (c *CommandToken) GetRawValue() string {
	return c.Value
}

func (c *CommandToken) GetStart() uint32 {
	return c.Start
}

func (c *CommandToken) SetValue(input string) error {
	c.Value = input
	return nil
}
