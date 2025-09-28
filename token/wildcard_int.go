package token

import "strconv"

type WildacrdIntToken struct {
	Value    string `json:"value"`
	RawValue string `json:"raw_value"`
	Start    uint32 `json:"start"`
	Int      int    `json:"int"`
}

func (w *WildacrdIntToken) GetKind() TokenKind {
	return KindWildcardInt
}

func (w *WildacrdIntToken) GetValue() any {
	return w.Int
}

func (w *WildacrdIntToken) GetRawValue() string {
	return w.RawValue
}

func (w *WildacrdIntToken) GetStart() uint32 {
	return w.Start
}

func (w *WildacrdIntToken) SetValue(input string) error {
	if input == "*" {
		w.Value = input
		w.RawValue = input
		w.Int = 0
		return nil
	}
	value, err := strconv.Atoi(input)
	if err != nil {
		return err
	}
	w.Value = input
	w.RawValue = input
	w.Int = value
	return nil
}

func (w *WildacrdIntToken) GetInt() int {
	return w.Int
}

func (w *WildacrdIntToken) IsWildcard() bool {
	return w.Value == "*"
}
