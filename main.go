package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/respectZ/command-parser/lexer"
	"github.com/respectZ/command-parser/parser"
)

func main() {
	http.HandleFunc("/lexer", handleLexer)
	http.HandleFunc("/command", handleCommand)

	http.ListenAndServe("127.0.0.1:8080", nil)
}

func handleLexer(w http.ResponseWriter, req *http.Request) {
	response := Response{
		Success: false,
	}
	encoder := json.NewEncoder(w)

	b, err := io.ReadAll(req.Body)
	if err != nil {
		response.Error = err.Error()
		encoder.Encode(response)
		return
	}
	input := string(b)
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		response.Error = err.Error()
		encoder.Encode(response)
		return
	}
	response.Success = true
	response.Result = tokens
	for _, to := range tokens {
		fmt.Printf("val %+v, type: %v\n", to, to.GetKind())
	}
	encoder.Encode(response)
}

func handleCommand(w http.ResponseWriter, req *http.Request) {
	response := Response{
		Success: false,
	}
	encoder := json.NewEncoder(w)
	b, err := io.ReadAll(req.Body)
	if err != nil {
		response.Error = err.Error()
		encoder.Encode(response)
		return
	}
	input := string(b)
	cmd, err := parser.Parse(input)
	if err != nil {
		response.Error = err.Error()
		response.Result = cmd
		encoder.Encode(response)
		return
	}
	response.Success = true
	response.Result = cmd
	err = encoder.Encode(response)
	if err != nil {
		log.Printf("fail %v\n", err)
	}
}

type Response struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Result  any    `json:"result"`
}
