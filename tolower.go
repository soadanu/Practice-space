package main

import (
	"fmt"
	"strings"
)

func ToLower(s string) string {
	return strings.ToLower(s)
}

func main() {
	fmt.Println(ToLower("HELLO"))
}
