package main

import (
	"fmt"
	"regexp"

	"github.com/rhecs/slogmask"
)

func main() {
	m := slogmask.New(slogmask.WithRule(slogmask.Rule{
		Name:    "order_id",
		Pattern: regexp.MustCompile(`ORD-\d{6}`),
		Mask: func(string) string {
			return "ORD-****"
		},
	}))

	fmt.Println(m.String("order=ORD-123456 phone=13800138000"))
}
