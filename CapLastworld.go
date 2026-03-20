package main

import (
	"fmt"
	"strings"
)

func LastToUpper(s []string, n int) string {
	for i := n; i < len(s); i++ {
		s[i] = strings.ToUpper(s[i])
	}
	return strings.Join(s, " ")
}

func main() {
	fmt.Println(LastToUpper([]string{"this", "is", "so", "excitiing"}, 2))
}
