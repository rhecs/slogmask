package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/rhecs/slogmask"
)

func main() {
	fmt.Println(slogmask.String("phone=13800138000 email=alice@example.com"))

	logger := slog.New(slogmask.NewHandler(slog.NewJSONHandler(os.Stdout, nil)))
	logger.Info(
		"payment created",
		"phone", "13800138000",
		"password", "secret",
		"authorization", "Bearer abcdefghijklmnopqrstuvwxyz",
	)
}
