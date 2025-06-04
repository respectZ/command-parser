package types

type RawMessage struct {
	// Provides a raw-text equivalent of the current message.
	Rawtext []RawMessage `json:"rawtext"`
	// Provides a token that will get replaced with the value of a score.
	Score RawMessageScore `json:"score"`
	// Provides a string literal value to use.
	Text string `json:"text"`
	// Provides a translation token where, if the client has an
	// available resource in the players' language which matches
	// the token, will get translated on the client.
	Translate string `json:"translate"`
	// Arguments for the translation token. Can be either an array
	// of strings or RawMessage containing an array of raw text
	// objects.
	With []RawMessage `json:"with"`
}

// Provides a description of a score token to use within a raw message.
type RawMessageScore struct {
	// Name of the score value to match.
	Name string `json:"name"`
	// Name of the objective to match.
	Objective string `json:"objective"`
}

func (r *RawMessage) IsEmpty() bool {
	return len(r.Rawtext) == 0 && r.Score.Name == "" && r.Score.Objective == "" && r.Text == "" && r.Translate == "" && len(r.With) == 0
}
