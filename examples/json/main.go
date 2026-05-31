package main

import (
	"fmt"

	"github.com/rhecs/slogmask"
)

func main() {
	out, err := slogmask.JSON([]byte(`{
		"user": {
			"phone": "13800138000",
			"email": "alice@example.com"
		},
		"access_token": "secret-token"
	}`))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(out))
}
