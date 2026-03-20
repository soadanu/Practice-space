package main

import (
	"fmt"
)

func Isempty(s string) bool {
	return s == " "
}

func main() {
	fmt.Println(Isempty(" "))
	fmt.Println(Isempty("hello"))
}
