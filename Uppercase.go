package main

import (
	"fmt"
	"strings"
)

func Up(s string) string {
	return strings.ToLower(s)
}

func main() {
	fmt.Println(Up("hELLO"))
}
