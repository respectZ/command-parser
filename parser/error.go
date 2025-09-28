package parser

import "github.com/respectZ/command-parser/token"

type ParseErrorCode int

const (
	ParseErrorCodeNoTokens ParseErrorCode = iota
	ParseErrorCodeCommandNotFound
	ParseErrorCodeIncompleteCommand
	ParseErrorCodeInvalidToken
	ParseErrorCodeNoOverload
)

type ParseError struct {
	Code  ParseErrorCode
	Start uint32
	Size  uint32
	Msg   string
}

func (e *ParseError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	switch e.Code {
	case ParseErrorCodeNoTokens:
		return "no tokens found"
	case ParseErrorCodeCommandNotFound:
		return "command not found"
	case ParseErrorCodeIncompleteCommand:
		return "incomplete command"
	case ParseErrorCodeInvalidToken:
		return "invalid token"
	default:
		return "unknown parse error"
	}
}

func parseErrorNoTokens(msg ...string) *ParseError {
	m := ""
	if len(msg) > 0 {
		m = msg[0]
	}
	return &ParseError{Code: ParseErrorCodeNoTokens, Msg: m}
}

func parseErrorCommandNotFound(msg ...string) *ParseError {
	m := ""
	if len(msg) > 0 {
		m = msg[0]
	}
	return &ParseError{Code: ParseErrorCodeCommandNotFound, Msg: m}
}

func parseErrorIncompleteCommand(msg ...string) *ParseError {
	m := ""
	if len(msg) > 0 {
		m = msg[0]
	}
	return &ParseError{Code: ParseErrorCodeIncompleteCommand, Msg: m}
}

func parseErrorInvalidToken(msg string, tok token.Token) *ParseError {
	size := uint32(len(tok.GetRawValue()))
	return &ParseError{Code: ParseErrorCodeInvalidToken, Msg: msg, Start: tok.GetStart(), Size: size}
}

func parseErrorNoOverload() *ParseError {
	return &ParseError{Code: ParseErrorCodeNoOverload, Msg: "no overload matched"}
}
