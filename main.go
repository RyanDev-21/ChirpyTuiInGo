package main

import (
	"encoding/json"
	"fmt"

	"github.com/RyanDev-21/api/store"
)

func main() {
	type jsonToken struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"RefreshToken"`
	}
	tokens := jsonToken{
		AccessToken:  "one",
		RefreshToken: "two",
	}
	bytes, err := json.Marshal(tokens)
	if err != nil {
		panic(err)
	}
	err = store.SaveTokens(bytes)
	if err != nil {
		fmt.Printf("failed to write into a file:%s", err)
	}
}
